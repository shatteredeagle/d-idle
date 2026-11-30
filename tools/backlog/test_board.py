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

    def test_queued_verify_ready_blocked(self):
        self.put("q", "Queued")
        self.put("v", "Verify", updated="2026-11-20T00:00:00Z")
        self.put("open", "Proposed")
        self.put("waits", "Proposed")
        self.put("free", "To Do")
        self.put("gone", "Done")
        deps = {4: ["TASK-3", "TASK-2"], 5: ["TASK-2", "TASK-6"]}  # waits: on open (open) and v (Verify); free: on v and gone
        for n, ds in deps.items():
            f = self.r / "backlog" / "tasks" / ("task-%d - x.md" % n)
            f.write_text(f.read_text().replace("owns: []\n", "owns: []\ndependencies:\n" + "".join("  - %s\n" % d for d in ds)))
        self.commit("t")
        now = 1795953600  # 2026-11-29 12:00 UTC
        b = board.build(self.r, "main", now=now, queue={"agent/q": {"status": "queued"}})
        self.assertEqual([(r["card"], r["queue"]) for r in b["queued"]], [("q", "queued")])
        self.assertEqual([(r["card"], r["age"]) for r in b["verify"]], [("v", 9)])
        self.assertEqual([r["card"] for r in b["ready"]], ["free"])
        self.assertEqual([(r["card"], r["blocked_by"]) for r in b["blocked"]], [("waits", ["open"])])
        out = board.text(b)
        for s in ("QUEUED (1)", "VERIFY (1)", "  9d ", "READY (1)", "BLOCKED (1)", "(blocked by open)"):
            self.assertIn(s, out)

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

    def test_in_progress_grouped_by_milestone(self):
        ms = self.r / "backlog" / "milestones"
        ms.mkdir()
        (ms / "m-5 - vault-tabs.md").write_text('---\nid: m-5\ntitle: "Vault tabs"\n---\n')
        (ms / "m-10 - tooling.md").write_text('---\nid: m-10\ntitle: "Backlog and merge tooling"\n---\n')
        for name, mid in (("tabui", "m-5"), ("boardx", "m-10"), ("loose", None), ("tabapi", "m-5")):
            self.put(name, "In Progress")
            if mid:
                f = self.r / "backlog" / "tasks" / ("task-%d - x.md" % self.n)
                f.write_text(f.read_text().replace("status: In Progress\n", "status: In Progress\nmilestone: %s\n" % mid))
        self.commit("cards")
        b = board.build(self.r, "main", queue={})
        self.assertEqual([r["milestone"] for r in b["in_progress"]], ["Backlog and merge tooling", "Vault tabs", "Vault tabs", ""])
        t = board.text(b)
        self.assertTrue(t.startswith("MILESTONES"))
        self.assertIn("m-5 Vault tabs: 0/2 done", t)
        self.assertLess(t.index(" [Vault tabs]"), t.index(" [no milestone]"))

    def test_dark_section_and_in_progress_count(self):
        self.put("work", "In Progress")
        self.put("dark-bot.x", "Dark")
        d = self.r / "data" / "darklaunch"
        d.mkdir(parents=True)
        (d / "bot.x.json").write_text(json.dumps({"name": "bot.x", "status": "trial", "dark_since": "2026-11-20", "review_by": "2026-12-09"}))
        (d / "bot.y.json").write_text(json.dumps({"name": "bot.y", "status": "by_design", "dark_since": "2026-11-20", "review_by": "2026-12-09"}))
        self.commit("cards")
        b = board.build(self.r, "main", queue={})
        self.assertEqual(len(b["in_progress"]), 1)
        self.assertEqual([r["name"] for r in b["dark"]], ["bot.x"])
        t = board.text(b)
        self.assertIn("IN PROGRESS (1)", t)
        self.assertIn("DARK (1)", t)
        self.assertIn("bot.x", t.split("DARK (1)")[1])

    def test_reap_dry_run_then_apply(self):
        self.put("idle", "In Progress", created="2020-01-01T00:00:00Z")
        self.put("busy", "In Progress", created="2020-01-01T00:00:00Z")
        self.commit("base")
        subprocess.run(G + ["checkout", "-q", "-b", "agent/busy"], cwd=self.r, check=True)
        self.commit("busy: unmerged work")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        argv = ["--repo", str(self.r), "--ref", "main"]
        f = self.r / "backlog" / "tasks" / "task-1 - x.md"
        before = f.read_text()
        self.assertEqual(reap_stale.main(argv), 0)
        self.assertEqual(f.read_text(), before)
        self.assertEqual(reap_stale.main(argv + ["--apply"]), 0)
        self.assertIn("status: Deferred", f.read_text())
        self.assertIn("reap_stale.py", f.read_text())
        self.assertIn("status: In Progress", (self.r / "backlog" / "tasks" / "task-2 - x.md").read_text())

    def test_reap_partially_merged_goes_to_todo(self):
        # a merged slice with a box left over, and a slice with a ticked box, are To Do with a remaining line; a card nobody started is Deferred
        self.put("slice", "In Progress", created="2020-01-01T00:00:00Z")
        self.put("ticked", "In Progress", created="2020-01-01T00:00:00Z")
        self.put("never", "In Progress", created="2020-01-01T00:00:00Z")
        self.commit("base")
        p = self.r / "backlog" / "tasks" / "task-2 - x.md"
        p.write_text(p.read_text().replace("- [ ] #1 x", "- [x] #1 x\n- [ ] #2 live check"))
        subprocess.run(G + ["checkout", "-q", "-b", "agent/slice"], cwd=self.r, check=True)
        self.commit("slice: first slice")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        subprocess.run(G + ["merge", "-q", "--no-ff", "-m", "Merge agent/slice", "agent/slice"], cwd=self.r, check=True)
        self.assertEqual(reap_stale.main(["--repo", str(self.r), "--ref", "main", "--apply"]), 0)
        got = {n: (self.r / "backlog" / "tasks" / ("task-%d - x.md" % n)).read_text() for n in (1, 2, 3)}
        self.assertIn("status: In Progress", got[1])  # its branch is merged: kept for closing, never reset (cardsweep)
        self.assertNotIn("remaining:", got[1])
        self.assertIn("status: To Do", got[2])
        self.assertIn("remaining: live check", got[2])
        self.assertIn("status: Deferred", got[3])
        self.assertNotIn("remaining:", got[3])

    def test_reap_keeps_card_with_merged_owned_paths(self):
        # work merged under the card's owns: paths since it was created (no merge commit naming the branch) is not stale
        self.put("owned", "In Progress", created="2020-01-01T00:00:00Z")
        f = self.r / "backlog" / "tasks" / "task-1 - x.md"
        f.write_text(f.read_text().replace("owns: []\n", "owns:\n  - \"pkg/owned/\"\n"))
        self.commit("base")
        (self.r / "pkg" / "owned").mkdir(parents=True)
        (self.r / "pkg" / "owned" / "a.go").write_text("package owned\n")
        self.commit("owned: code")
        self.assertEqual(reap_stale.main(["--repo", str(self.r), "--ref", "main", "--apply"]), 0)
        self.assertIn("status: In Progress", f.read_text())
        self.assertNotIn("reap_stale.py", f.read_text())


if __name__ == "__main__":
    unittest.main()
