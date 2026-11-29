#!/usr/bin/env python3
"""Tests of tools/backlog/board.py and reap_stale.py on a temp git repo. Run: python3 -I tools/backlog/test_board.py"""
import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import board  # noqa: E402
import reap_stale  # noqa: E402

G = ["git", "-c", "user.name=t", "-c", "user.email=t@t"]


def card(n, name, status, created="2026-11-20T00:00:00Z", updated="2026-11-20T00:00:00Z"):
    return ("---\nid: TASK-%d\ntitle: '%s: it''s the thing'\nstatus: %s\ncreated_date: '%s'\nupdated_date: '%s'\ncard: \"%s\"\nowns: []\n"
            'branch: "agent/%s"\n---\n\n## Acceptance Criteria\n<!-- AC:BEGIN -->\n- [ ] #1 x\n<!-- AC:END -->\n') % (n, name, status, created, updated, name, name)


class Board(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.r = Path(self.d.name)
        subprocess.run(["git", "init", "-q", "-b", "main", str(self.r)], check=True)
        (self.r / "backlog" / "tasks").mkdir(parents=True)
        os.environ["D2_MERGEQ_QUEUE"] = str(self.r / "no-queue.jsonl")
        self.n = 0

    def tearDown(self):
        self.d.cleanup()

    def put(self, *a, **k):
        self.n += 1
        (self.r / "backlog" / "tasks" / ("task-%d - x.md" % self.n)).write_text(card(self.n, *a, **k))

    def commit(self, msg):
        subprocess.run(["git", "add", "-A"], cwd=self.r, check=True)
        subprocess.run(G + ["commit", "-q", "--allow-empty", "-m", msg], cwd=self.r, check=True)

    def test_board_sections_and_card_first(self):
        self.put("live", "In Progress")
        self.put("newer", "Proposed", created="2026-11-28T00:00:00Z")
        self.put("older", "To Do", created="2026-11-01T00:00:00Z")
        self.put("fin", "Done", updated="2026-11-29T10:00:00Z")
        self.put("ancient", "Done", updated="2026-01-01T00:00:00Z")
        self.put("parked", "Deferred")
        self.commit("live: first slice")
        q = {"agent/live": {"branch": "agent/live", "status": "running"}}
        b = board.build(self.r, "main", now=time.mktime((2026, 11, 29, 12, 0, 0, 0, 0, 0)), queue=q)
        self.assertEqual([r["card"] for r in b["in_progress"]], ["live"])
        self.assertEqual(b["in_progress"][0]["queue"], "running")
        self.assertEqual(b["in_progress"][0]["title"], "it's the thing")
        self.assertEqual(b["open_counts"], {"To Do": 1, "Proposed": 1})
        self.assertEqual([r["card"] for r in b["open_newest"]], ["newer", "older"])
        self.assertEqual([r["card"] for r in b["done_recent"]], ["fin"])
        self.assertEqual(b["deferred"], 1)
        t = board.text(b)
        self.assertTrue(t.splitlines()[1].lstrip().startswith("live"))
        self.assertNotIn("TASK-", t)
        r = subprocess.run([sys.executable, "-I", board.__file__, "--repo", str(self.r), "--ref", "main", "--json"], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(json.loads(r.stdout)["in_progress"][0]["card"], "live")

    def test_reap_dry_run_then_apply(self):
        self.put("idle", "In Progress", created="2020-01-01T00:00:00Z")
        self.put("busy", "In Progress", created="2020-01-01T00:00:00Z")
        self.commit("busy: still going")
        argv = ["--repo", str(self.r), "--ref", "main"]
        f = self.r / "backlog" / "tasks" / "task-1 - x.md"
        before = f.read_text()
        self.assertEqual(reap_stale.main(argv), 0)
        self.assertEqual(f.read_text(), before)
        self.assertEqual(reap_stale.main(argv + ["--apply"]), 0)
        self.assertIn("status: Deferred", f.read_text())
        self.assertIn("reap_stale.py", f.read_text())
        self.assertIn("status: In Progress", (self.r / "backlog" / "tasks" / "task-2 - x.md").read_text())


if __name__ == "__main__":
    unittest.main()
