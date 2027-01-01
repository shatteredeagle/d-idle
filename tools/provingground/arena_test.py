#!/usr/bin/env python3
"""Tests of arena.py (stdlib unittest, fixtures built in a temp dir, no network, no clock)."""
import io
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import arena  # noqa: E402

BOT, D2D = "b" * 64, "d" * 64


def mk(root, key, variant, seed, status, reason="", rc=0, results=True, bot=BOT, d2d=D2D):
    d = os.path.join(root, "%s-%s-%s" % (key, variant, seed))
    os.makedirs(os.path.join(d, "out"))
    with open(os.path.join(d, "RUN.txt"), "w") as f:
        f.write("row x class C seed %s key %s variant %s\nrc %s\n" % (seed, key, variant, rc))
    if results:
        res = {"status": status, "reason": reason, "prov": {"bot_sha256": bot, "d2d_sha256": d2d}}
        with open(os.path.join(d, "out", "results.json"), "w") as f:
            json.dump({"results": [res]}, f)


def fill(root, key, variant, kills, n, start=0, **kw):
    for i in range(n):
        mk(root, key, variant, start + i, "GREEN" if i < kills else "RED", **kw)


def run_cmd(*args):
    buf, old = io.StringIO(), sys.stdout
    sys.stdout = buf
    try:
        rc = arena.main(["arena.py"] + list(args))
    finally:
        sys.stdout = old
    return rc, buf.getvalue()


class Stats(unittest.TestCase):
    def test_wilson(self):
        lo, hi = arena.wilson(37, 60)
        self.assertEqual((round(100 * lo), round(100 * hi)), (49, 73))

    def test_fisher(self):
        self.assertLess(arena.fisher_two_sided(37, 60, 15, 60), 0.001)
        self.assertAlmostEqual(arena.fisher_two_sided(5, 10, 5, 10), 1.0)
        self.assertAlmostEqual(arena.fisher_two_sided(3, 3, 0, 3), 0.1, places=6)


class Reader(unittest.TestCase):
    def setUp(self):
        self.t = tempfile.TemporaryDirectory()
        self.root = self.t.name

    def tearDown(self):
        self.t.cleanup()

    def test_classes_and_faults(self):
        fill(self.root, "sorc-a", "pk4", 3, 5)  # 3 GREEN, 2 RED
        mk(self.root, "sorc-a", "pk4", 10, "VOID", "never engaged")
        mk(self.root, "sorc-a", "pk4", 11, "VOID", "Door cleared: killed by the leveler")
        mk(self.root, "sorc-a", "pk4", 12, "GREEN", results=False)  # no results.json
        mk(self.root, "sorc-a", "pk4", 13, "GREEN", rc=7)  # harness rc
        mk(self.root, "sorc-a", "pk4", 14, "RED", rc=3)  # rc 3 is a normal end
        runs, unf = arena.read_arena(self.root)
        t = arena.Tally(runs)
        self.assertEqual((t.started, t.kills, t.noengage, t.leveler, len(t.faults)), (8, 3, 1, 1, 2))
        rc, out = run_cmd("report", self.root)
        self.assertEqual(rc, 0)
        self.assertIn(arena.HEADER, out)
        self.assertIn("sensitivity: if 1 leveler-kill counted as kill: 4/8", out)
        self.assertIn("harness fault (excluded)", out)
        self.assertIn("hero sorc-a", out)

    def test_blocks_pooled(self):
        fill(self.root, "k1", "baseline@slot1", 2, 4)
        fill(self.root, "k1", "baseline@slot2", 1, 4, start=100)
        rc, out = run_cmd("report", self.root)
        self.assertIn("baseline", out)
        self.assertIn("started   8  kills   3", out)
        self.assertIn("block slot1", out)
        self.assertIn("block slot2", out)

    def test_unfinished_skipped(self):
        d = os.path.join(self.root, "k-v-1")
        os.makedirs(d)
        with open(os.path.join(d, "RUN.txt"), "w") as f:
            f.write("row x class C seed 1 key k variant v\n")
        runs, unf = arena.read_arena(self.root)
        self.assertEqual((runs, unf), ([], ["k-v-1"]))


class Compare(unittest.TestCase):
    def setUp(self):
        self.t = tempfile.TemporaryDirectory()
        self.root = self.t.name

    def tearDown(self):
        self.t.cleanup()

    def test_different_lower(self):
        fill(self.root, "k", "pk4", 37, 60)
        fill(self.root, "k", "pk4-slow-cast", 15, 60)
        rc, out = run_cmd("compare", self.root, "pk4", "pk4-slow-cast", "--expect", "lower")
        self.assertEqual(rc, 0)
        self.assertIn("verdict: DIFFERENT, pk4-slow-cast lower", out)
        self.assertIn("expect lower: PASS", out)
        rc, out = run_cmd("compare", self.root, "pk4", "pk4-slow-cast", "--expect", "none")
        self.assertEqual(rc, 1)

    def test_small_difference_not_separated(self):
        fill(self.root, "k", "a", 100, 200)
        fill(self.root, "k", "b", 82, 200)  # 18 points, p < 0.05 but under 20 points
        runs, _ = arena.read_arena(self.root)
        rc, verdict, _ = arena.compare(runs, "a", "b", lambda s: None)
        self.assertEqual(verdict, "NOT SEPARATED")

    def test_few_runs_not_separated(self):
        fill(self.root, "k", "a", 3, 3)
        fill(self.root, "k", "b", 0, 3)  # 100 points but p = 0.1
        runs, _ = arena.read_arena(self.root)
        self.assertEqual(arena.compare(runs, "a", "b", lambda s: None)[1], "NOT SEPARATED")

    def test_mixed_sha_refused(self):
        fill(self.root, "k", "a", 30, 40)
        fill(self.root, "k", "b", 5, 40, bot="c" * 64)
        rc, out = run_cmd("compare", self.root, "a", "b")
        self.assertEqual(rc, 2)
        self.assertIn("MIXED bot_sha256", out)
        self.assertNotIn("verdict", out)
        rc, out = run_cmd("compare", self.root, "a", "b", "--allow-mixed")
        self.assertEqual(rc, 0)
        self.assertIn("verdict: DIFFERENT", out)

    def test_mixed_d2d_refused(self):
        fill(self.root, "k", "a", 30, 40)
        fill(self.root, "k", "b", 5, 40, d2d="e" * 64)
        self.assertEqual(run_cmd("compare", self.root, "a", "b")[0], 2)

    def test_trustset(self):
        fill(self.root, "k", "pk4", 37, 60)
        fill(self.root, "k", "pk4-slow-cast", 15, 60)
        rc, out = run_cmd("trustset", self.root, "--control", "pk4", "--must-fail", "pk4-slow-cast")
        self.assertEqual(rc, 0)
        self.assertIn("trust set pk4-slow-cast: PASS", out)
        rc, out = run_cmd("trustset", self.root, "--control", "pk4-slow-cast", "--must-fail", "pk4")
        self.assertEqual(rc, 1)
        self.assertIn("trust set pk4: FAIL", out)


if __name__ == "__main__":
    unittest.main()
