#!/usr/bin/env python3
"""Tests for prio_sync.py: python3 -I tools/backlog/test_prio_sync.py"""
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import prio_sync  # noqa: E402


def card(tid, status="To Do", lane="", prio="medium", tiers=(), assignee=True):
    lab = "labels:\n" + "".join(f"  - {t}\n" for t in ("bot", *tiers))
    asg = "assignee:\n  - credit-runner\n" if assignee else "assignee: []\n"
    ln = f"lane: {lane}\n" if lane else ""
    return f"---\nid: TASK-{tid}\nstatus: {status}\n{asg}{lab}priority: {prio}\nordinal: 1\ncard: \"c{tid}\"\n{ln}---\n"


def fixture(tmp, cards):
    t = Path(tmp) / "backlog" / "tasks"
    t.mkdir(parents=True)
    for i, c in enumerate(cards, 1):
        (t / f"task-{i} - x.md").write_text(c)
    return Path(tmp)


class T(unittest.TestCase):
    def test_rules(self):
        cards = [
            card(1, lane="parked", prio="high"),          # parked -> low
            card(2, tiers=("T1",), prio="medium"),        # tier -> high
            card(3, tiers=("T3",), prio="high"),          # tier -> medium
            card(4, lane="later", tiers=("T4",)),         # T4 -> low
            card(5, lane="now", prio="medium"),           # now -> high
            card(6, lane="next", prio="high"),            # keep
            card(7, status="Verify", lane="parked", prio="high"),  # never touched
            card(8, status="Deferred", prio="high"),      # deferred -> low
        ]
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t, cards)
            got = {c: new for _, c, _, new in prio_sync.plan(r)[0]}
            self.assertEqual(got, {"c1": "low", "c2": "high", "c3": "medium", "c4": "low", "c5": "high", "c8": "low"})

    def test_write_idempotent_and_dry_run(self):
        with tempfile.TemporaryDirectory() as t:
            r = fixture(t, [card(1, lane="parked", prio="high", assignee=False)])
            p = r / "backlog" / "tasks" / "task-1 - x.md"
            prio_sync.main(["--root", t])
            self.assertIn("priority: high", p.read_text())
            prio_sync.main(["--root", t, "--write"])
            self.assertIn("priority: low\nordinal: 1", p.read_text())
            self.assertEqual(prio_sync.plan(r)[0], [])
            self.assertEqual(prio_sync.plan(r)[1], ["c1"])


if __name__ == "__main__":
    unittest.main()
