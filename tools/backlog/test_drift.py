#!/usr/bin/env python3
"""Tests of tools/backlog/drift.py on a temp git repo. Run: python3 -I tools/backlog/test_drift.py"""
import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import drift  # noqa: E402

G = ["git", "-c", "user.name=t", "-c", "user.email=t@t"]


def task(n, card, status, boxes, owns=(), branch=None, updated=None):
    ac = "\n".join("- [%s] #%d step" % ("x" if b else " ", i + 1) for i, b in enumerate(boxes))
    o = "owns:\n" + "".join('  - "%s"\n' % p for p in owns) if owns else "owns: []\n"
    return ('---\nid: TASK-%d\ntitle: "%s: what"\nstatus: %s\nlabels:\n  - "G-A"\ncard: "%s"\n%sbranch: "agent/%s"\n%s---\n\n'
            '## Acceptance Criteria\n<!-- AC:BEGIN -->\n%s\n<!-- AC:END -->\n') % (n, card, status, card, o, branch or card, "updated_date: '%sT00:00:00Z'\n" % updated if updated else "", ac)


class Drift(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.r = Path(self.d.name)
        subprocess.run(["git", "init", "-q", "-b", "main", str(self.r)], check=True)
        (self.r / "backlog" / "tasks").mkdir(parents=True)

    def tearDown(self):
        self.d.cleanup()

    def put(self, n, *a, **k):
        (self.r / "backlog" / "tasks" / ("task-%d - x.md" % n)).write_text(task(n, *a, **k))

    def commit(self, msg, date=None):
        env = dict(os.environ)
        if date:
            env["GIT_COMMITTER_DATE"] = env["GIT_AUTHOR_DATE"] = date
        subprocess.run(["git", "add", "-A"], cwd=self.r, check=True)
        subprocess.run(G + ["commit", "-q", "-m", msg], cwd=self.r, check=True, env=env)

    def rep(self):
        return drift.report(self.r, "main", 14, queue={})

    def test_a_all_ticked_but_open(self):
        self.put(1, "one", "In Progress", [1, 1])
        self.put(2, "two", "Proposed", [1, 0])
        self.commit("t")
        out = self.rep()
        self.assertEqual([l for l in out if l.startswith("A ")], ["A TASK-1 one [In Progress]: all 2 acceptance boxes ticked"])

    def test_f_verify_too_long_and_d_accepts_verify(self):
        for n, upd in ((1, "2026-11-01 10:00"), (2, "2026-11-25 10:00")):
            (self.r / "backlog" / "tasks" / ("task-%d - x.md" % n)).write_text(
                task(n, "v%d" % n, "Verify", [1]).replace("---\n\n", "updated_date: '%s'\n---\n\n" % upd, 1))
        self.commit("t")
        subprocess.run(G + ["commit", "-q", "--allow-empty", "-m", "Merge agent/v1: x"], cwd=self.r, check=True)
        now = 1795953600  # 2026-11-29 12:00 UTC
        out = drift.report(self.r, "main", 14, queue={}, now=now)
        self.assertEqual(out, ["F TASK-1 v1 [Verify]: in Verify for 28 days (merged, not checked live): run the live check, then -s Done with a verified: line"])
        self.assertEqual(drift.as_json(out, "main")["counts"]["F"], 1)

    def test_b_done_with_unticked(self):
        self.put(1, "one", "Done", [1, 0, 0])
        self.put(2, "two", "Done", [1])
        self.commit("t")
        out = self.rep()
        self.assertEqual(len(out), 1)
        self.assertTrue(out[0].startswith("B TASK-1") and "2 of 3" in out[0])

    def test_c_stale_in_progress(self):
        (self.r / "pkg").mkdir()
        (self.r / "pkg" / "a.go").write_text("x")
        self.put(1, "stale", "In Progress", [0], owns=["pkg/a.go"])
        self.commit("old", date="2020-01-01T00:00:00")
        self.put(2, "fresh", "In Progress", [0], owns=["pkg/b.go"])
        (self.r / "pkg" / "b.go").write_text("x")
        self.commit("new")
        out = self.rep()
        self.assertEqual([l.split()[1] for l in out if l.startswith("C ")], ["TASK-1"])

    def test_d_merged_but_open(self):
        self.put(1, "one", "In Progress", [0])
        self.put(2, "two", "Done", [1])
        self.put(3, "three", "Proposed", [0])
        self.commit("base")
        subprocess.run(G + ["checkout", "-q", "-b", "agent/one"], cwd=self.r, check=True)
        (self.r / "f").write_text("1")
        self.commit("work")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        subprocess.run(G + ["merge", "-q", "--no-ff", "-m", "Merge agent/one: did it", "agent/one"], cwd=self.r, check=True)
        subprocess.run(G + ["commit", "-q", "--allow-empty", "-m", "x"], cwd=self.r, check=True)
        subprocess.run(G + ["checkout", "-q", "-b", "other"], cwd=self.r, check=True)
        (self.r / "g").write_text("1")
        self.commit("w2")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        subprocess.run(G + ["merge", "-q", "--no-ff", "-m", "Merge other: closes task-3 and agent/two", "other"], cwd=self.r, check=True)
        d = [l.split()[1] for l in self.rep() if l.startswith("D ")]
        self.assertEqual(sorted(d), ["TASK-1", "TASK-3"])

    def test_d_branch_group_and_json(self):
        self.put(1, "w1", "In Progress", [0], branch="words", updated="2020-01-01")
        self.put(2, "w2", "Proposed", [1, 1], branch="words")
        self.put(3, "w3", "Done", [1], branch="words")
        self.commit("base")
        subprocess.run(G + ["checkout", "-q", "-b", "agent/words"], cwd=self.r, check=True)
        (self.r / "f").write_text("1")
        self.commit("work")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        subprocess.run(G + ["merge", "-q", "--no-ff", "-m", "Merge agent/words: data+ui", "agent/words"], cwd=self.r, check=True)
        lines = self.rep()
        self.assertEqual(sorted(l.split()[1] for l in lines if l.startswith("D ")), ["TASK-1", "TASK-2"])
        r = subprocess.run([sys.executable, "-I", drift.__file__, "--repo", str(self.r), "--ref", "main", "--json"], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0)
        j = json.loads(r.stdout)
        self.assertEqual(j["total"], len(lines))
        self.assertEqual(j["counts"], {"A": 1, "B": 0, "C": 0, "D": 2, "E": 1, "F": 0})
        self.assertEqual(j["ids"]["A"], ["TASK-2"])
        self.assertEqual(sorted(j["ids"]["D"]), ["TASK-1", "TASK-2"])

    def merge_branch(self, branch, files, msg):
        subprocess.run(G + ["checkout", "-q", "-b", branch], cwd=self.r, check=True)
        for f in files:
            (self.r / f).parent.mkdir(parents=True, exist_ok=True)
            (self.r / f).write_text("x")
        self.commit("work")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        subprocess.run(G + ["merge", "-q", "--no-ff", "-m", msg, branch], cwd=self.r, check=True)

    def test_d_skips_card_only_merge_flags_code_merge(self):
        self.put(1, "cardy", "Proposed", [0])
        self.put(2, "codey", "Proposed", [0])
        self.commit("base")
        self.merge_branch("agent/cardy", ["backlog/merge-lines/cardy.txt", "docs/BACKLOG.md", "CHANGELOG.md", "docs/INDEX.md", "docs/OWNERS", "docs/plan/STATUS.md"], "Merge agent/cardy: cards")
        self.merge_branch("agent/codey", ["backlog/x.md", "internal/a.go"], "Merge agent/codey: code")
        self.assertEqual([l.split()[1] for l in self.rep() if l.startswith("D ")], ["TASK-2"])

    def test_recent_open_counts_young_unclosed_code_merges(self):
        self.put(1, "cardy", "Proposed", [0])
        self.put(2, "codey", "In Progress", [0])
        self.put(3, "done", "Done", [1])
        self.commit("base")
        self.merge_branch("agent/cardy", ["backlog/a.md"], "Merge agent/cardy: cards")
        self.merge_branch("agent/codey", ["internal/a.go"], "Merge agent/codey: code")
        self.merge_branch("agent/done", ["internal/b.go"], "Merge agent/done: code")
        now = time.time()
        self.assertEqual(drift.recent_open(self.r, "main", now=now), ["TASK-2"])
        self.assertEqual(drift.recent_open(self.r, "main", now=now + 8 * 86400), [])
        r = subprocess.run([sys.executable, "-I", drift.__file__, "--repo", str(self.r), "--ref", "main"], capture_output=True, text=True)
        self.assertIn("merged < 7 days ago, not Done: 1", r.stdout)
        r = subprocess.run([sys.executable, "-I", drift.__file__, "--repo", str(self.r), "--ref", "main", "--summary"], capture_output=True, text=True)
        self.assertIn("merged <7d ago, not Done 1;", r.stdout)

    def test_e_stale_in_progress(self):
        self.put(1, "idle", "In Progress", [0], updated="2020-01-01")
        self.put(2, "named", "In Progress", [0], updated="2020-01-01")
        self.put(3, "queued", "In Progress", [0], updated="2020-01-01")
        self.put(4, "branchy", "In Progress", [0])
        self.put(5, "waiting", "Proposed", [0])
        self.commit("old", date="2020-01-01T00:00:00")
        (self.r / "g").write_text("1")
        self.commit("named: fresh work")
        subprocess.run(G + ["checkout", "-q", "-b", "agent/branchy"], cwd=self.r, check=True)
        (self.r / "f").write_text("1")
        self.commit("wip")
        subprocess.run(["git", "checkout", "-q", "main"], cwd=self.r, check=True)
        q = {"agent/queued": {"branch": "agent/queued", "status": "queued"}}
        e = [l.split()[1] for l in drift.report(self.r, "main", 3, queue=q) if l.startswith("E ")]
        self.assertEqual(e, ["TASK-1", "TASK-2"])  # a commit on main naming the card is a merged slice, not activity
        # a merged queue entry is not an open one
        q = {"agent/queued": {"branch": "agent/queued", "status": "merged"}}
        e = [l.split()[1] for l in drift.report(self.r, "main", 3, queue=q) if l.startswith("E ")]
        self.assertEqual(e, ["TASK-1", "TASK-2", "TASK-3"])

    def test_stale_never_reports_epoch_zero(self):
        # no commits and no dates: unknown, not stale; old owns commit: real age; recent owns commit: not stale; updated_date fallback
        self.put(1, "nodata", "In Progress", [0], owns=["pkg/none.go"])
        self.put(2, "oldcommit", "In Progress", [0], owns=["pkg/old.go"])
        self.put(3, "newcommit", "In Progress", [0], owns=["pkg/new.go"])
        self.put(4, "datedonly", "In Progress", [0], owns=["pkg/dated.go"], updated="2026-12-01")
        (self.r / "pkg").mkdir()
        (self.r / "pkg" / "old.go").write_text("1")
        self.commit("old", date="2026-12-01T12:00:00+00:00")
        (self.r / "pkg" / "new.go").write_text("1")
        self.commit("new", date="2026-12-07T10:00:00+00:00")
        now = drift.stamp_epoch("2026-12-07T12:00:00+00:00")
        hits = drift.stale(self.r, "main", drift.load(self.r), 3, now=now, queue={})
        self.assertEqual([(t["id"], age) for t, age, _ in hits], [("TASK-2", 6), ("TASK-4", 6)])
        self.assertTrue(all(last > 0 for _, _, last in hits))

    def test_dark_cards_are_exempt_from_every_stale_rule(self):
        self.put(1, "idle", "In Progress", [0], updated="2020-01-01")
        self.put(2, "dark-bot.x", "Dark", [1])
        self.commit("old", date="2020-01-01T00:00:00")
        lines = drift.report(self.r, "main", 3, queue={})
        self.assertEqual([l.split()[1] for l in lines if l.startswith("E ")], ["TASK-1"])
        self.assertFalse([l for l in lines if "TASK-2" in l])

    def test_clean_and_exit_zero(self):
        self.put(1, "one", "Done", [1])
        self.commit("t")
        self.assertEqual(self.rep(), [])
        r = subprocess.run([sys.executable, "-I", drift.__file__, "--repo", str(self.r), "--ref", "main"], capture_output=True, text=True)
        self.assertEqual((r.returncode, r.stdout), (0, ""))

    def test_summary_is_a_warning_only(self):
        self.put(1, "one", "Proposed", [1, 1])
        self.commit("t")
        r = subprocess.run([sys.executable, "-I", drift.__file__, "--repo", str(self.r), "--ref", "main", "--summary"], capture_output=True, text=True)
        self.assertEqual(r.returncode, 0)
        self.assertTrue(r.stdout.startswith("WARN drift: 1 finding(s) (A all boxes ticked but open 1"), r.stdout)
        self.assertIn("WARN drift: A TASK-1", r.stdout)

    def test_no_tasks_dir(self):
        d = tempfile.mkdtemp()
        subprocess.run(["git", "init", "-q", d], check=True)
        self.assertEqual(drift.report(d, "HEAD"), [])


if __name__ == "__main__":
    unittest.main()
