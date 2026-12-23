#!/usr/bin/env python3
"""Tests for windows-check.sh. Run: python3 -I tools/ci/test_windows_check.py (needs go)."""
import os
import shutil
import subprocess
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
SCRIPT = os.path.join(HERE, "windows-check.sh")

CI = """jobs:
  w:
    steps:
      - name: Windows unit tests (a)
        run: go test -count=1 -p 2 ./a
"""
GOOD = "package a\n\nfunc F() int { return 1 }\n"
BAD = 'package a\n\nimport "syscall"\n\nfunc F() any { return &syscall.SysProcAttr{Setsid: true} }\n'


def run(files, args=(), fake_go=None):
    d = tempfile.mkdtemp()
    try:
        os.makedirs(os.path.join(d, ".github/workflows"))
        os.makedirs(os.path.join(d, "a"))
        os.makedirs(os.path.join(d, "b"))
        with open(os.path.join(d, "go.mod"), "w") as f:
            f.write("module m\n\ngo 1.21\n")
        with open(os.path.join(d, ".github/workflows/ci.yml"), "w") as f:
            f.write(CI)
        for name, text in files.items():
            with open(os.path.join(d, name), "w") as f:
                f.write(text)
        env = dict(os.environ, WINCHECK_DIR=d, WINCHECK_SKIP=os.path.join(d, "skip.txt"))
        if fake_go:
            # a fake go in front of PATH: list/env/vet behave as scripted, calls are counted in $WINCHECK_COUNT
            bindir = os.path.join(d, "fakebin")
            os.makedirs(bindir)
            gp = os.path.join(bindir, "go")
            with open(gp, "w") as f:
                f.write(fake_go)
            os.chmod(gp, 0o755)
            env["PATH"] = bindir + os.pathsep + env["PATH"]
            env["WINCHECK_COUNT"] = os.path.join(d, "vet.count")
        p = subprocess.run(["bash", SCRIPT, *args], capture_output=True, text=True, env=env)
        return p.returncode, p.stdout + p.stderr
    finally:
        shutil.rmtree(d)


@unittest.skipUnless(shutil.which("go"), "go not installed")
class WindowsCheck(unittest.TestCase):
    def test_ci_package_clean(self):
        rc, out = run({"a/a.go": GOOD})
        self.assertEqual(rc, 0, out)
        self.assertIn("windows-check ok", out)

    def test_unix_only_api_in_ci_package_fails(self):
        rc, out = run({"a/a.go": BAD})
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL windows-check", out)

    def test_unix_only_test_file_fails_test_compile(self):
        t = 'package a\n\nimport ("syscall";"testing")\n\nfunc TestX(t *testing.T) { _ = syscall.Stat_t{} }\n'
        rc, out = run({"a/a.go": GOOD, "a/a_test.go": t})
        self.assertEqual(rc, 1, out)

    def test_explicit_package_checked(self):
        rc, out = run({"a/a.go": GOOD, "b/b.go": BAD.replace("package a", "package b")}, ["./b"])
        self.assertEqual(rc, 1, out)


FAKE_GO = """#!/bin/sh
case "$1" in
list) echo m/a ;;
env) if [ "$2" = GOROOT ]; then echo "$FAKE_GOROOT"; else echo 'GOOS="windows"'; fi ;;
vet) echo x >> "$WINCHECK_COUNT"; echo "%s" >&2; exit 1 ;;
*) exit 0 ;;
esac
"""


@unittest.skipUnless(shutil.which("bash"), "bash not installed")
class StdMissing(unittest.TestCase):
    def test_not_in_std_is_environment_exit_with_dump_and_one_retry(self):
        rc, out = run({"a/a.go": GOOD}, fake_go=FAKE_GO % "package slices is not in std")
        self.assertEqual(rc, 3, out)
        self.assertIn("ENVIRONMENT windows-check", out)
        self.assertIn("--- go env", out)
        self.assertIn("--- GOROOT listing", out)
        self.assertIn("--- host load", out)
        self.assertIn("retrying once", out)

    def test_real_vet_error_stays_branch_failure_without_retry(self):
        rc, out = run({"a/a.go": GOOD}, fake_go=FAKE_GO % "a/a.go:3:1: undefined: x")
        self.assertEqual(rc, 1, out)
        self.assertIn("FAIL windows-check", out)
        self.assertNotIn("ENVIRONMENT", out)
        self.assertNotIn("retrying", out)


if __name__ == "__main__":
    unittest.main()
