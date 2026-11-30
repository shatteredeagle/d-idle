#!/usr/bin/env python3
"""Tests for archive_old.py: python3 -I tools/backlog/test_archive_old.py"""
import sys
import tempfile
import unittest
from datetime import datetime
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import archive_old  # noqa: E402

NOW = datetime(2026, 11, 29)


def card(n, status="Done", ms="m-1", date="2026-10-01", deps="[]", parent=""):
    p = f"parent_task_id: TASK-{parent}\n" if parent else ""
    return f"---\nid: TASK-{n}\nstatus: {status}\nmilestone: {ms}\ndependencies: {deps}\n{p}updated_date: '{date} 10:00'\n---\n"


def fixture(tmp, cards, doc=""):
    r = Path(tmp)
    (r / "backlog" / "tasks").mkdir(parents=True)
    (r / "docs").mkdir()
    (r / "docs" / "x.md").write_text(doc)
    for n, text in cards.items():
        (r / "backlog" / "tasks" / f"task-{n} - x.md").write_text(text)
    return r


def ids(res):
    return sorted(c["id"] for c, _ in res)


class T(unittest.TestCase):
    def test_age_milestone_deps_docs(self):
        cards = {
            1: card(1),                              # old, closed milestone: archive
            2: card(2, date="2026-11-20"),           # too young
            3: card(3, ms="m-2"),                    # milestone m-2 still has an open card
            4: card(4, ms="m-2", status="To Do"),
            5: card(5, ms="m-3"),                    # depended on by 6
            6: card(6, ms="m-3", deps="\n  - TASK-5\n"),
            7: card(7, ms="m-4"),                    # named in docs
            8: card(8, ms="m-5", status="Deferred"),  # not Done
            11: card(11, ms=""),                     # no milestone
            13: card(13, ms="m-8", date="2026-11-25", parent=14),  # young child stays
            14: card(14, ms="m-8"),                  # old parent of a card that stays
        }
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t, cards, doc="see TASK-7 here")
            arch, kept = archive_old.plan(r, 14, NOW)
            # TASK-5 is depended on by 6 only, and 6 is archived with it
            self.assertEqual(ids(arch), ["TASK-1", "TASK-5", "TASK-6"])
            self.assertEqual(ids(kept), ["TASK-14", "TASK-7"])

    def test_dependency_from_open_card_keeps(self):
        cards = {1: card(1, ms="m-1"), 2: card(2, ms="m-2", status="To Do", deps="\n  - TASK-1\n")}
        with tempfile.TemporaryDirectory() as t:
            arch, kept = archive_old.plan(fixture(t, cards), 14, NOW)
            self.assertEqual(ids(arch), [])
            self.assertEqual(ids(kept), ["TASK-1"])

    def test_dry_run_default(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t, {1: card(1)})
            self.assertEqual(archive_old.main(["--root", str(r), "--now", "2026-11-29"]), 0)
            self.assertTrue((r / "backlog" / "tasks" / "task-1 - x.md").exists())


if __name__ == "__main__":
    unittest.main()
