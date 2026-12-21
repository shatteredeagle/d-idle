#!/usr/bin/env python3
"""Tests of tools/backlog/hygiene.py on a fake backlog. Run: python3 -I tools/backlog/test_hygiene.py"""
import json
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
         updated=OLD, extra=""):
    ac = "\n".join("- [%s] #%d s" % ("x" if b else " ", i + 1) for i, b in enumerate(boxes))
    lab = "labels:\n" + "".join("  - %s\n" % x for x in labels) if labels else "labels: []\n"
    o = "owns:\n" + "".join('  - "%s"\n' % p for p in owns) if owns else "owns: []\n"
    d = "dependencies:\n" + "".join("  - TASK-%d\n" % x for x in deps) if deps else "dependencies: []\n"
    ln = ("lane: %s\n" % lane) if lane else ""
    nt = ('lane_note: "%s"\n' % note) if note else ""
    return ("---\nid: TASK-%d\ntitle: \"%s\"\nstatus: %s\ncreated_date: '%s'\nupdated_date: '%s'\n%s%s%s%s%s%scard: \"c%d\"\n%s---\n\n"
            "## Acceptance Criteria\n<!-- AC:BEGIN -->\n%s\n<!-- AC:END -->\n") % (
        n, title or "c%d: what" % n, status, updated, updated, lab, d, o, ln, nt, "", n, extra, ac)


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

    def test_verify_metrics(self):
        res = self.run_((1, card(1, status="Verify", boxes=(1, 0))), (2, card(2, status="Verify", boxes=(1, 1), extra='live_check: "run x"\n')),
                        (3, card(3, status="Verify", boxes=(0,), updated=time.strftime("%Y-%m-%d"))), (4, card(4, status="Verify", boxes=(0,), extra='controls: "c"\n')))
        self.assertEqual(res["verify_old_unchecked"], ["TASK-1"])
        self.assertEqual(res["verify_all_ticked"], ["TASK-2"])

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
        self.assertEqual(run("--check").returncode, 1)
        self.assertEqual(run("--write-baseline").returncode, 0)
        self.assertEqual(json.loads(base.read_text())["no_lane_label"], 1)
        self.assertEqual(run("--check").returncode, 0)


if __name__ == "__main__":
    unittest.main()
