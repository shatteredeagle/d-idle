#!/usr/bin/env python3
"""Tests for docs_hygiene.py on throwaway git repos. Run: python3 -I tools/ci/test_docs_hygiene.py"""
import contextlib
import io
import json
import os
import subprocess
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import docs_hygiene  # noqa: E402


class T(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.d = self.tmp.name
        subprocess.run(["git", "init", "-q", "-b", "main", self.d], check=True)

    def tearDown(self):
        self.tmp.cleanup()

    def w(self, rel, text):
        p = os.path.join(self.d, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "w") as f:
            f.write(text)

    def run_check(self, *extra):
        subprocess.run(["git", "-C", self.d, "add", "-A"], check=True)
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = docs_hygiene.main(["--root", self.d, "--generated", "no", "--no-knobs", "--today", "2026-12-07"] + list(extra))
        return rc, out.getvalue()

    def test_clean(self):
        self.w("docs/a.md", "# A\n\nSee [b](b.md#sec-one) and [self](#a) and [web](https://x.y/z).\n")
        self.w("docs/b.md", "# B\n\n## Sec one\n\n[a](a.md)\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 0, out)

    def test_missing_target(self):
        self.w("docs/a.md", "[gone](nope.md)\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 1)
        self.assertIn("FAIL link: docs/a.md", out)

    def test_missing_anchor(self):
        self.w("docs/a.md", "[x](b.md#nowhere)\n")
        self.w("docs/b.md", "# B\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 1)
        self.assertIn("missing anchor #nowhere", out)

    def test_fences_code_placeholder_ignored(self):
        self.w("docs/a.md", "```\n[x](nope.md)\n```\n`[y](nope2.md)` and [z](...)\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 0, out)

    def test_banner_to_nowhere(self):
        self.w("docs/a.md", "# A\n\n> status: superseded by [new](new.md)\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 1)
        self.assertIn("FAIL banner: docs/a.md", out)

    def test_allow_list_needs_reason(self):
        self.w("docs/a.md", "[x](nope.md)\n")
        self.w("tools/ci/docs_hygiene_allow.txt", "docs/a.md | nope.md | placeholder for the test\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 0, out)
        self.w("tools/ci/docs_hygiene_allow.txt", "docs/a.md | nope.md\n")
        rc, out = self.run_check()
        self.assertEqual(rc, 1)
        self.assertIn("FAIL allow", out)

    def test_stale_generated_block(self):
        self.w("docs/INDEX.md", "# old\n")
        self.w("tools/cleanup/build_index.py", "import sys\nsys.exit(1)\n")
        subprocess.run(["git", "-C", self.d, "add", "-A"], check=True)
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = docs_hygiene.main(["--root", self.d, "--generated", "yes", "--no-knobs"])
        self.assertEqual(rc, 1)
        self.assertIn("FAIL stale: docs/INDEX.md", out.getvalue())
        # a fresh index passes, and the agent-branch default skips the check
        self.w("tools/cleanup/build_index.py", "import sys\nsys.exit(0)\n")
        subprocess.run(["git", "-C", self.d, "add", "-A"], check=True)
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            rc = docs_hygiene.main(["--root", self.d, "--generated", "yes", "--no-knobs"])
        self.assertEqual(rc, 0, out.getvalue())

    def test_overdue_darklaunch_is_warn(self):
        self.w("data/darklaunch/a.b.json", json.dumps({"name": "a.b", "status": "dark", "review_by": "2026-12-01"}))
        self.w("data/darklaunch/c.d.json", json.dumps({"name": "c.d", "status": "dark", "review_by": "2026-12-20"}))
        rc, out = self.run_check()
        self.assertEqual(rc, 0)
        self.assertIn("WARN darklaunch: data/darklaunch/a.b.json: review_by 2026-12-01", out)
        self.assertNotIn("c.d.json", out)

    def test_orphan_is_warn(self):
        self.w("docs/lonely.md", "# Lonely\n")
        self.w("docs/archive/old.md", "# Old\n")
        subprocess.run(["git", "-C", self.d, "add", "-A"], check=True)
        env = dict(os.environ, GIT_AUTHOR_DATE="2026-01-01T00:00:00", GIT_COMMITTER_DATE="2026-01-01T00:00:00")
        subprocess.run(["git", "-C", self.d, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "x"], check=True, env=env)
        rc, out = self.run_check()
        self.assertEqual(rc, 0)
        self.assertIn("WARN orphan: docs/lonely.md", out)
        self.assertNotIn("archive/old.md", out)

    def test_orphan_skips_record_groups(self):
        for f in ("docs/soaks/a.md", "docs/probes/a.md", "docs/upstream/a.md", "docs/ui/redesign-2026-11-14/briefs/B1.md", "docs/research/a.md"):
            self.w(f, "# X\n")
        subprocess.run(["git", "-C", self.d, "add", "-A"], check=True)
        env = dict(os.environ, GIT_AUTHOR_DATE="2026-01-01T00:00:00", GIT_COMMITTER_DATE="2026-01-01T00:00:00")
        subprocess.run(["git", "-C", self.d, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "x"], check=True, env=env)
        rc, out = self.run_check()
        self.assertEqual(rc, 0)
        self.assertIn("1 WARN orphan docs", out)
        self.assertIn("docs/research/a.md", out)


if __name__ == "__main__":
    unittest.main()
