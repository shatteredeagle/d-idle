#!/usr/bin/env python3
"""Tests for parent_sync.py: python3 -I tools/backlog/test_parent_sync.py"""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import parent_sync  # noqa: E402


def card(tid, key, extra=""):
    return f"---\nid: TASK-{tid}\ntitle: >-\n  {key}: x\nstatus: To Do\ndependencies: []\nordinal: 1000\ncard: \"{key}\"\n{extra}---\n\nbody\n"


def fixture(tmp):
    r = Path(tmp)
    (r / "backlog" / "tasks").mkdir(parents=True)
    t = r / "backlog" / "tasks"
    (t / "task-1 - p.md").write_text(card(1, "fam-x"))
    (t / "task-2 - a.md").write_text(card(2, "x-a"))
    (t / "task-3 - b.md").write_text(card(3, "x-b", "parent_task_id: TASK-9\n"))
    (t / "task-4 - o.md").write_text(card(4, "other"))
    (r / "backlog" / "families.json").write_text(json.dumps({"families": {"fam-x": "x-.*"}}))
    return r


class T(unittest.TestCase):
    def test_dry_then_write_then_idempotent(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t)
            self.assertEqual(parent_sync.main(["--root", t]), 0)
            self.assertNotIn("parent_task_id: TASK-1", (r / "backlog/tasks/task-2 - a.md").read_text())
            parent_sync.main(["--root", t, "--write"])
            a = (r / "backlog/tasks/task-2 - a.md").read_text()
            self.assertIn("dependencies: []\nparent_task_id: TASK-1\nordinal: 1000", a)
            self.assertIn("parent_task_id: TASK-1\n", (r / "backlog/tasks/task-3 - b.md").read_text())
            self.assertNotIn("parent_task_id", (r / "backlog/tasks/task-4 - o.md").read_text())
            self.assertNotIn("parent_task_id", (r / "backlog/tasks/task-1 - p.md").read_text())
            self.assertEqual(parent_sync.plan(r)[0], [])

    def test_missing_parent_is_a_problem(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t)
            (r / "backlog/families.json").write_text(json.dumps({"families": {"fam-none": "x-.*"}}))
            self.assertEqual(parent_sync.main(["--root", t]), 1)


if __name__ == "__main__":
    unittest.main()
