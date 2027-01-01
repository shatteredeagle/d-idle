#!/usr/bin/env python3
"""Tests for checkscope.py: four sample diffs by --files, then real git repos. Run: python3 -I tools/ci/test_checkscope.py"""
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import checkscope  # noqa: E402

ME = str(HERE / "checkscope.py")


class T(unittest.TestCase):
    def test_four_sample_diffs(self):
        v = checkscope.verdict
        self.assertEqual(v(["internal/bot/goal.go", "docs/x.md"]), "light")          # code and docs only
        self.assertEqual(v(["backlog/tasks/task-1 - x.md", "docs/INDEX.md"]), "light")  # cards only
        self.assertEqual(v(["tools/cleanup/build_index.py"]), "full")                 # a generator
        self.assertEqual(v(["internal/x.go", "data/seeds/heldout.d/a.json"]), "full")  # seeds, mixed with code
        self.assertEqual(v(["ui/tools/wirecheck.py"]), "full")
        self.assertEqual(v(["tools/ci/check.sh"]), "full")
        self.assertEqual(v(["tools/sharedgen/sharedgen.py", "docs/a.md"]), "full")

    def test_every_scope_entry_flips_to_full(self):
        for pre in checkscope.SCOPE_PREFIXES:
            self.assertEqual(checkscope.verdict([pre + "x/y.json"]), "full", pre)
        for f in checkscope.SCOPE_FILES:
            self.assertEqual(checkscope.verdict([f]), "full", f)
        for f in ("data/heroes/k1/a.json", "internal/plandata/b.json", "data/darklaunch-cap.json", "data/darklaunch/x.json", "docs/knobs.md"):
            self.assertEqual(checkscope.verdict([f]), "full", f)
        self.assertEqual(checkscope.verdict(["data/other/a.json", "docs/knobs2.md"]), "light")

    def test_unsure_is_full(self):
        self.assertEqual(checkscope.verdict([]), "full")
        self.assertEqual(checkscope.verdict(["docs/a.md"], forced=True), "full")
        self.assertEqual(checkscope.verdict(["docs/a.md"], on_main=True), "full")

    def git(self, *a):
        subprocess.run(["git", "-C", self.r, "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), check=True, capture_output=True)

    def run_(self, env=None):
        e = {"PATH": os.environ["PATH"], "HOME": self.r}
        e.update(env or {})
        return subprocess.run([sys.executable, "-I", ME], cwd=self.r, capture_output=True, text=True, env=e).stdout.strip()

    def test_real_repo(self):
        with tempfile.TemporaryDirectory() as self.r:
            self.git("init", "-q", "-b", "main")
            Path(self.r, "a.txt").write_text("1")
            self.git("add", "-A")
            self.git("commit", "-q", "-m", "base")
            self.assertEqual(self.run_(), "full")  # HEAD is main
            self.git("update-ref", "refs/remotes/origin/main", "HEAD")
            self.git("checkout", "-q", "-b", "agent/x")
            self.assertEqual(self.run_(), "full")  # empty diff: unsure
            Path(self.r, "docs").mkdir()
            Path(self.r, "docs", "a.md").write_text("x")
            self.git("add", "-A")
            self.git("commit", "-q", "-m", "docs")
            self.assertEqual(self.run_(), "light")
            self.assertEqual(self.run_({"FULL_CHECKS": "1"}), "full")
            Path(self.r, "tools").mkdir()
            Path(self.r, "tools", "g.py").write_text("x")  # uncommitted generator change still counts
            self.assertEqual(self.run_(), "full")

    def test_main_push_with_pg_base_is_scoped(self):
        with tempfile.TemporaryDirectory() as self.r:
            self.git("init", "-q", "-b", "main")
            Path(self.r, "a.txt").write_text("1")
            self.git("add", "-A")
            self.git("commit", "-q", "-m", "base")
            before = subprocess.run(["git", "-C", self.r, "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
            Path(self.r, "docs").mkdir()
            Path(self.r, "docs", "a.md").write_text("x")
            self.git("add", "-A")
            self.git("commit", "-q", "-m", "docs")
            main = {"GITHUB_REF": "refs/heads/main"}
            self.assertEqual(self.run_(main), "full")  # main with no base: unsure
            self.assertEqual(self.run_({**main, "PG_BASE": before}), "light")  # push of a docs-only head
            self.assertEqual(self.run_({**main, "PG_BASE": "0" * 40}), "full")  # first push of a branch: no base
            self.assertEqual(self.run_({**main, "PG_BASE": before, "FULL_CHECKS": "1"}), "full")  # the nightly
            Path(self.r, "tools").mkdir()
            Path(self.r, "tools", "g.py").write_text("x")
            self.git("add", "-A")
            self.git("commit", "-q", "-m", "gen")
            self.assertEqual(self.run_({**main, "PG_BASE": before}), "full")


if __name__ == "__main__":
    unittest.main()
