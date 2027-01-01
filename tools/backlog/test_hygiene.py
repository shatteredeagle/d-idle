#!/usr/bin/env python3
"""Tests of tools/backlog/hygiene.py on a fake backlog. Run: python3 -I tools/backlog/test_hygiene.py"""
import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import hygiene  # noqa: E402

RULES = [("tools/", "ops", ""), ("internal/", "bot", ""), ("ui/", "ui", "")]
NOW = time.time()
OLD = "2020-01-01"


def card(n, status="To Do", labels=("lane-ops",), owns=("tools/x.py",), deps=(), lane="next", title=None, boxes=(), note="",
         updated=OLD, extra="", key=None):
    ac = "\n".join("- [%s] #%d s" % ("x" if b else " ", i + 1) for i, b in enumerate(boxes))
    lab = "labels:\n" + "".join("  - %s\n" % x for x in labels) if labels else "labels: []\n"
    o = "owns:\n" + "".join('  - "%s"\n' % p for p in owns) if owns else "owns: []\n"
    d = "dependencies:\n" + "".join("  - TASK-%d\n" % x for x in deps) if deps else "dependencies: []\n"
    ln = ("lane: %s\n" % lane) if lane else ""
    nt = ('lane_note: "%s"\n' % note) if note else ""
    return ("---\nid: TASK-%d\ntitle: \"%s\"\nstatus: %s\ncreated_date: '%s'\nupdated_date: '%s'\n%s%s%s%s%s%scard: \"%s\"\n%s---\n\n"
            "## Acceptance Criteria\n<!-- AC:BEGIN -->\n%s\n<!-- AC:END -->\n") % (
        n, title or "c%d: what" % n, status, updated, updated, lab, d, o, ln, nt, "", key or "c%d" % n, extra, ac)


class Hygiene(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.r = Path(self.d.name)
        (self.r / "backlog" / "tasks").mkdir(parents=True)
        self.touched, self.idle = {}, set()

    def tearDown(self):
        self.d.cleanup()

    def run_(self, *cards):
        for n, text in cards:
            (self.r / "backlog" / "tasks" / ("task-%d - x.md" % n)).write_text(text)
        tasks = hygiene.load(self.r)
        fns = {"touched": lambda t: self.touched.get(t["id"]), "idle": lambda t: t["id"] in self.idle}
        return hygiene.compute(tasks, RULES, fns, NOW)

    def test_clean(self):
        res = self.run_((1, card(1)), (2, card(2, status="Done", boxes=(1,), deps=())))
        self.assertEqual({k: v for k, v in res.items() if v}, {})

    def test_no_lane_label_and_mismatch(self):
        res = self.run_((1, card(1, labels=())), (2, card(2, labels=("lane-ui",))), (3, card(3, status="Done", labels=())))
        self.assertEqual(res["no_lane_label"], ["TASK-1"])
        self.assertEqual(res["lane_mismatch"], ["TASK-2"])

    def test_epic_needs_no_lane_label(self):
        res = self.run_((1, card(1, labels=(), key="epic-act1")), (2, card(2, labels=())))
        self.assertEqual(res["no_lane_label"], ["TASK-2"])

    def test_verify_metrics(self):
        res = self.run_((1, card(1, status="Verify", boxes=(1, 0))), (2, card(2, status="Verify", boxes=(1, 1), extra='live_check: "run x"\n')),
                        (3, card(3, status="Verify", boxes=(0,), updated=time.strftime("%Y-%m-%d"))), (4, card(4, status="Verify", boxes=(0,), extra='controls: "c"\n')))
        self.assertEqual(res["verify_old_unchecked"], ["TASK-1"])
        self.assertEqual(res["verify_all_ticked"], ["TASK-2"])

    def test_verify_all_ticked_live_row_exemption(self):
        hdr = "| Card | Box | What | How | Seen |\n|---|---|---|---|---|\n"
        c = (1, card(1, status="Verify", boxes=(1, 1)))
        def run(rows):
            (self.r / "docs").mkdir(exist_ok=True)
            (self.r / "docs" / "live-checks.md").write_text(hdr + rows)
            res = self.run_(c)
            return hygiene.compute(hygiene.load(self.r), RULES, {"touched": lambda t: None, "idle": lambda t: False}, NOW, hygiene.live_open(self.r))["verify_all_ticked"]
        self.assertEqual(run("| TASK-1 c1 | - | x | y | open |\n"), [])
        self.assertEqual(run("| TASK-1 c1 | #2 | x | y | open |\n"), [])
        self.assertEqual(run(""), ["TASK-1"])
        self.assertEqual(run("| TASK-1 c1 | - | x | y | 2026-12-22, owner |\n"), ["TASK-1"])
        self.assertEqual(run("| TASK-2 c2 | - | x | y | open |\n"), ["TASK-1"])

    def test_done_unticked(self):
        res = self.run_((1, card(1, status="Done", boxes=(1, 0))), (2, card(2, status="Done", boxes=(1, 0), extra="partial: true\n")),
                        (3, card(3, status="Done", boxes=(1, 1))))
        self.assertEqual(res["done_unticked"], ["TASK-1"])

    def test_stale_proposed(self):
        self.touched = {"TASK-1": 90, "TASK-2": 5}
        res = self.run_((1, card(1, status="Proposed")), (2, card(2)), (3, card(3, status="In Progress")))
        self.assertEqual(res["stale_proposed"], ["TASK-1"])

    def test_dead_dependency(self):
        res = self.run_((1, card(1, status="Done")), (2, card(2, status="Deferred", lane="parked", note="r")), (3, card(3, deps=(1,))),
                        (4, card(4, deps=(2,))), (5, card(5, deps=(99,))), (6, card(6, deps=(3,))))
        self.assertEqual(res["dead_dependency"], ["TASK-3", "TASK-4", "TASK-5"])

    def test_in_progress_idle(self):
        self.idle = {"TASK-1"}
        res = self.run_((1, card(1, status="In Progress")), (2, card(2, status="In Progress")))
        self.assertEqual(res["in_progress_idle"], ["TASK-1"])

    def test_waiting_and_parked_notes(self):
        res = self.run_((1, card(1, lane="waiting-owner")), (2, card(2, lane="waiting-owner", note="which door?")),
                        (3, card(3, status="Deferred", lane="parked")), (4, card(4, lane="parked", note="later")))
        self.assertEqual(res["waiting_no_question"], ["TASK-1"])
        self.assertEqual(res["parked_no_note"], ["TASK-3"])

    def test_duplicates_empty_owns_scheme(self):
        res = self.run_((1, card(1, title="same: x")), (2, card(2, title="Same:  x")), (3, card(3, owns=())),
                        (4, card(4, lane="")), (5, card(5, status="Deferred", lane="next", note="n")),
                        (6, card(6, status="Done", title="same: x")))
        self.assertEqual(res["duplicate_titles"], ["TASK-1", "TASK-2"])
        self.assertEqual(res["empty_owns"], ["TASK-3"])
        self.assertEqual(res["scheme"], ["TASK-4", "TASK-5"])

    def test_check_ratchet(self):
        res = {k: [] for k, _ in hygiene.METRICS}
        res["no_lane_label"] = ["TASK-1", "TASK-2"]
        self.assertEqual(hygiene.worse(res, {"no_lane_label": 2}), [])
        self.assertEqual(hygiene.worse(res, {"no_lane_label": 1}), [("no_lane_label", 2, 1)])
        self.assertEqual(hygiene.worse(res, {}), [("no_lane_label", 2, 0)])

    def test_cli_check_and_baseline(self):
        subprocess.run(["git", "init", "-q", "-b", "main", str(self.r)], check=True)
        (self.r / "backlog" / "tasks" / "task-1 - x.md").write_text(card(1, labels=()))
        base = self.r / "b.json"
        me = str(Path(hygiene.__file__))
        run = lambda *a: subprocess.run([sys.executable, "-I", me, "--repo", str(self.r), "--baseline", str(base)] + list(a), capture_output=True, text=True)
        self.assertEqual(run().returncode, 0)
        self.assertEqual(run("--check-baseline").returncode, 1)
        self.assertEqual(run("--write-baseline").returncode, 0)
        self.assertEqual(json.loads(base.read_text())["no_lane_label"], 1)
        self.assertEqual(run("--check-baseline").returncode, 0)


REPO = Path(__file__).resolve().parent.parent.parent
ME = str(Path(hygiene.__file__))
# One violation per blocking metric: a card that adds exactly +1 to it (clean base has 0 of everything).
VIOLATION = {
    "no_lane_label": lambda n: card(n, labels=()),
    "lane_mismatch": lambda n: card(n, labels=("lane-ui",)),
    "verify_all_ticked": lambda n: card(n, status="Verify", boxes=(1,), updated=time.strftime("%Y-%m-%d"), extra='live_check: "x"\n'),
    "done_unticked": lambda n: card(n, status="Done", boxes=(1, 0)),
    "dead_dependency": lambda n: card(n, deps=(999,)),
    "waiting_no_question": lambda n: card(n, lane="waiting-owner"),
    "parked_no_note": lambda n: card(n, lane="parked"),
    "duplicate_titles": lambda n: card(n, title="clean: what 1"),
    "empty_owns": lambda n: card(n, owns=()),
    "scheme": lambda n: card(n, lane=""),
}
CLOCK = {
    "verify_old_unchecked": lambda n: card(n, status="Verify", boxes=(0,)),
    "in_progress_idle": lambda n: card(n, status="In Progress", extra='branch: "agent/nobranch%d"\n' % n),
}


class DeltaGate(unittest.TestCase):
    """The blocking gate is a delta against a base ref, computed here in the same environment (R1 #2, docs/process/backlog-hygiene.md)."""

    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.r = Path(self.d.name)
        self.tasks = self.r / "backlog" / "tasks"
        self.tasks.mkdir(parents=True)
        (self.r / "tools" / "lanes").mkdir(parents=True)
        (self.r / "tools" / "lanes" / "lanes.tsv").write_text((REPO / "tools" / "lanes" / "lanes.tsv").read_text())
        self.git("init", "-q", "-b", "main")
        self.card(1, card(1, title="clean: what 1", owns=("tools/x.py",)))
        self.card(2, card(2, title="clean: what 2"))

    def tearDown(self):
        self.d.cleanup()

    def git(self, *a):
        subprocess.run(["git", "-C", str(self.r), "-c", "user.name=t", "-c", "user.email=t@t"] + list(a), check=True, capture_output=True)

    def card(self, n, text):
        (self.tasks / ("task-%d - x.md" % n)).write_text(text)

    def commit(self, msg="c"):
        self.git("add", "-A")
        self.git("commit", "-q", "-m", msg)

    def mark_main(self):
        self.commit("base")
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        self.git("checkout", "-q", "-b", "agent/x")

    def check(self, *flags, clock="0", strict="1"):
        env = {"PATH": os.environ["PATH"], "HYGIENE_CLOCK": clock, "HYGIENE_STRICT": strict, "D2_MERGEQ_QUEUE": str(self.r / "none.jsonl"), "HOME": str(self.r)}
        return subprocess.run([sys.executable, "-I", ME, "--repo", str(self.r), "--baseline", str(self.r / "no-baseline.json"), "--check"] + list(flags),
                              capture_output=True, text=True, env=env)

    def test_clean_branch_passes(self):
        self.mark_main()
        self.card(3, card(3, title="clean: what 3"))
        self.commit()
        r = self.check()
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)

    def test_each_blocking_metric_fails_when_a_branch_adds_one(self):
        self.mark_main()
        for metric, mk in VIOLATION.items():
            with self.subTest(metric=metric):
                self.git("checkout", "-q", "-B", "agent/" + metric, "origin/main")
                self.card(50, mk(50))
                self.commit()
                r = self.check()
                self.assertEqual(r.returncode, 1, "%s not caught:\n%s%s" % (metric, r.stdout, r.stderr))
                self.assertIn("WORSE hygiene %s:" % metric, r.stdout)
                failed = [ln for ln in r.stdout.splitlines() if ln.startswith("backlog hygiene FAILED")]
                self.assertEqual(len(failed), 1, r.stdout)
                self.assertIn("%s " % metric, failed[0])  # the FAILED line itself names the metric and the card id
                self.assertIn("TASK-50", failed[0])

    def test_worse_metric_warns_and_exits_0_unless_strict(self):
        self.mark_main()
        self.card(50, VIOLATION["no_lane_label"](50))
        self.commit()
        r = self.check(strict="")
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertIn("WORSE hygiene no_lane_label:", r.stdout)
        self.assertIn("WARN backlog hygiene", r.stdout)
        self.assertNotIn("FAILED", r.stdout)
        self.assertEqual(self.check(strict="1").returncode, 1)
        self.assertEqual(self.check("--strict", strict="").returncode, 1)

    def test_clock_metrics_block_on_the_worker_host_only(self):
        self.mark_main()
        for metric, mk in CLOCK.items():
            with self.subTest(metric=metric):
                self.git("checkout", "-q", "-B", "agent/" + metric, "origin/main")
                self.card(60, mk(60))
                self.commit()
                on = self.check(clock="1")
                self.assertEqual(on.returncode, 1, "%s not caught on the worker host:\n%s" % (metric, on.stdout))
                off = self.check(clock="0")
                self.assertEqual(off.returncode, 0, off.stdout)
                self.assertIn("INFO hygiene %s:" % metric, off.stdout)

    def test_branch_not_touching_backlog_passes_when_main_is_above_the_old_baseline(self):
        for n in range(10, 15):  # main already carries 5 cards without a lane label; the committed baseline says 0
            self.card(n, card(n, labels=(), title="debt: %d" % n))
        self.mark_main()
        self.git("commit", "-q", "--allow-empty", "-m", "code only")
        (self.r / "tools" / "y.py").write_text("x = 1\n")
        self.commit()
        (self.r / "no-baseline.json").write_text("{}")
        self.assertEqual(self.check().returncode, 0)
        old = self.check()
        r = subprocess.run([sys.executable, "-I", ME, "--repo", str(self.r), "--baseline", str(self.r / "no-baseline.json"), "--check-baseline"],
                           capture_output=True, text=True)
        self.assertEqual(r.returncode, 1)
        self.assertEqual(old.returncode, 0)  # the same tree against the committed baseline is red; the delta gate is green

    def test_existing_debt_untouched_and_fixed_debt_pass(self):
        self.card(10, card(10, labels=(), title="debt: 10"))
        self.mark_main()
        self.card(11, card(11, title="clean: what 11"))
        self.card(10, card(10, title="debt: 10"))  # the branch fixes it
        self.commit()
        self.assertEqual(self.check().returncode, 0)

    def test_missing_base_ref_falls_back_to_baseline(self):
        self.commit("base")
        self.git("branch", "-m", "work")  # neither origin/main nor main exists
        (self.r / "no-baseline.json").write_text(json.dumps({k: 0 for k, _ in hygiene.METRICS}))
        self.card(50, card(50, labels=()))
        self.commit()
        r = self.check()
        self.assertEqual(r.returncode, 1)
        self.assertIn("WARN hygiene: base ref", r.stdout)

    def fork_then_main_moves(self, main_card_edit):
        """Branch forks from main now; main then changes a card (main_card_edit), moving origin/main ahead of the fork point."""
        self.mark_main()
        self.git("checkout", "-q", "-B", "main-next", "origin/main")
        main_card_edit()
        self.commit("main moves")
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        self.git("checkout", "-q", "agent/x")

    def test_stale_branch_without_card_changes_passes_against_newer_main(self):
        self.card(10, card(10, labels=(), title="debt: 10"))
        self.fork_then_main_moves(lambda: self.card(10, card(10, title="debt: 10")))  # main fixed the debt after the fork
        (self.r / "tools" / "y.py").write_text("x = 1\n")
        self.commit("code only")
        r = self.check()
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_stale_branch_adding_a_violation_still_fails(self):
        self.card(10, card(10, labels=(), title="debt: 10"))
        self.fork_then_main_moves(lambda: self.card(10, card(10, title="debt: 10")))
        self.card(50, card(50, labels=()))
        self.commit()
        r = self.check()
        self.assertEqual(r.returncode, 1, r.stdout)
        self.assertIn("WORSE hygiene no_lane_label:", r.stdout)

    def test_head_behind_newer_main_passes(self):
        """The main-CI race: origin/main is newer than the pushed sha and fixed debt; the older head must not go red."""
        self.card(10, card(10, labels=(), title="debt: 10"))
        self.mark_main()
        self.git("checkout", "-q", "-B", "main-next", "origin/main")
        self.card(10, card(10, title="debt: 10"))
        self.commit("main fixes")
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        self.git("checkout", "-q", "agent/x")  # HEAD is an ancestor of origin/main
        r = self.check()
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_check_baseline_clock_metrics_report_only(self):
        self.card(60, CLOCK["in_progress_idle"](60))
        self.commit("base")
        base = self.r / "b.json"
        base.write_text(json.dumps({k: 0 for k, _ in hygiene.METRICS}))
        def run(clock):
            env = {"PATH": os.environ["PATH"], "HYGIENE_CLOCK": clock, "D2_MERGEQ_QUEUE": str(self.r / "none.jsonl"), "HOME": str(self.r)}
            return subprocess.run([sys.executable, "-I", ME, "--repo", str(self.r), "--baseline", str(base), "--check-baseline"], capture_output=True, text=True, env=env)
        self.assertEqual(run("0").returncode, 0)
        self.assertIn("INFO hygiene in_progress_idle", run("0").stdout)
        self.assertEqual(run("1").returncode, 1)

    def test_delta_unit(self):
        a = {k: [] for k, _ in hygiene.METRICS}
        b = {k: [] for k, _ in hygiene.METRICS}
        a["no_lane_label"] = ["T1"]
        a["stale_proposed"] = ["T2"]
        self.assertEqual(hygiene.delta(a, b, enforce_clock=False), ([("no_lane_label", 1, 0)], [("stale_proposed", 1, 0)]))
        self.assertEqual(hygiene.delta(a, b, enforce_clock=True)[0], [("no_lane_label", 1, 0), ("stale_proposed", 1, 0)])
        b["no_lane_label"] = ["T9"]
        self.assertEqual(hygiene.delta(a, b, enforce_clock=False)[0], [])


if __name__ == "__main__":
    unittest.main()
