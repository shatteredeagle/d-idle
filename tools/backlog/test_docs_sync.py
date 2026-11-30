#!/usr/bin/env python3
"""Tests for docs_sync.py: python3 -I tools/backlog/test_docs_sync.py"""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import docs_sync  # noqa: E402


def fixture(tmp, milestone="m-5", path_exists=True):
    r = Path(tmp)
    (r / "backlog" / "milestones").mkdir(parents=True)
    (r / "backlog" / "milestones" / "m-5 - vault.md").write_text('---\nid: m-5\ntitle: "Vault tabs"\n---\n')
    (r / "docs").mkdir()
    if path_exists:
        (r / "docs" / "a.md").write_text("# a\n")
    (r / "backlog" / "doc-map.json").write_text(json.dumps({"docs": [
        {"id": 1, "title": "Vault Tabs design", "path": "docs/a.md", "milestone": milestone, "summary": "s"}]}))
    return r


class T(unittest.TestCase):
    def test_write_then_clean(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t)
            self.assertEqual(docs_sync.main(["--root", str(r), "--check"]), 1)
            self.assertEqual(docs_sync.main(["--root", str(r), "--write"]), 0)
            f = r / "backlog" / "docs" / "doc-1 - vault-tabs-design.md"
            txt = f.read_text()
            self.assertIn("`docs/a.md`", txt)
            self.assertIn("m-5 (Vault tabs)", txt)
            self.assertEqual(docs_sync.main(["--root", str(r), "--check"]), 0)
            f.write_text("drifted")
            self.assertEqual(docs_sync.main(["--root", str(r), "--check"]), 1)

    def test_dry_run_writes_nothing_and_stale_removed(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t)
            docs_sync.main(["--root", str(r)])
            self.assertFalse((r / "backlog" / "docs").exists())
            docs_sync.main(["--root", str(r), "--write"])
            stale = r / "backlog" / "docs" / "doc-9 - old.md"
            stale.write_text("x")
            docs_sync.main(["--root", str(r), "--write"])
            self.assertFalse(stale.exists())

    def test_bad_path_or_milestone_refuses(self):
        with tempfile.TemporaryDirectory() as t:
            self.assertEqual(docs_sync.main(["--root", str(fixture(t, path_exists=False)), "--write"]), 1)
        with tempfile.TemporaryDirectory() as t:
            self.assertEqual(docs_sync.main(["--root", str(fixture(t, milestone="m-99")), "--write"]), 1)


if __name__ == "__main__":
    unittest.main()
