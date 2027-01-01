#!/usr/bin/env python3
"""Tests for seedpool.py: fixtures only. Run: python3 -I tools/provingground/seedpool_test.py"""
import json
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import seedpool as sp  # noqa: E402

H1, H2 = "a" * 16, "b" * 16


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.ledger = os.path.join(self.d, "sub", "ledger.jsonl")
        self.pool_file = os.path.join(self.d, "labpool-x.json")
        self.write_pool({"seeds": [11, 12, 13, 14, 15], "registered_before_any_run": True})
        self.pool = sp.load_pools([self.pool_file])

    def write_pool(self, reg):
        json.dump({"labpool-x": reg}, open(self.pool_file, "w"))

    def test_draw_in_order_and_ledger(self):
        self.assertEqual(sp.draw(self.pool, self.ledger, "e1", H1, 2), [11, 12])
        self.assertEqual(sp.draw(self.pool, self.ledger, "e2", H2, 2), [13, 14])
        rows = [json.loads(l) for l in open(self.ledger)]
        self.assertEqual([(r["seed"], r["experiment"], r["manifest"]) for r in rows],
                         [(11, "e1", H1), (12, "e1", H1), (13, "e2", H2), (14, "e2", H2)])

    def test_pool_exhausted(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 4)
        with self.assertRaises(sp.Refused):
            sp.draw(self.pool, self.ledger, "e2", H2, 2)
        self.assertEqual(len(sp.load_ledger(self.ledger)), 4)

    def test_double_draw_of_a_seed_is_refused(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 1)
        # a ledger that names a seed twice is corrupt and stops every draw
        open(self.ledger, "a").write(json.dumps({"seed": 11, "experiment": "e9", "manifest": H2}) + "\n")
        with self.assertRaises(sp.Refused):
            sp.draw(self.pool, self.ledger, "e2", H2, 1)

    def test_same_experiment_cannot_draw_twice(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 1)
        with self.assertRaises(sp.Refused):
            sp.draw(self.pool, self.ledger, "e1", H1, 1)

    def test_bad_arguments(self):
        for exp, h, n in (("bad id", H1, 1), ("e", "XYZ", 1), ("e", H1, 0)):
            with self.assertRaises(sp.Refused):
                sp.draw(self.pool, self.ledger, exp, h, n)
        self.assertFalse(os.path.exists(self.ledger))

    def test_unregistered_pool_refused(self):
        self.write_pool({"seeds": [1, 2]})
        with self.assertRaises(sp.Refused):
            sp.load_pools([self.pool_file])
        self.write_pool({"seeds": [1, 1], "registered_before_any_run": True})
        with self.assertRaises(sp.Refused):
            sp.load_pools([self.pool_file])

    def rel(self, exp="e1", reason="launcher died", procs=lambda e: [], dry=False):
        return sp.release_unstarted(self.ledger, self.d, exp, reason, dry_run=dry, procs=procs, now="T")

    def test_release_unstarted_then_redraw(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 2)
        before = open(self.ledger).read()
        self.assertEqual(self.rel(dry=True), [11, 12])
        self.assertEqual(open(self.ledger).read(), before)
        self.assertEqual(self.rel(), [11, 12])
        after = open(self.ledger).read()
        self.assertTrue(after.startswith(before))  # append only
        last = json.loads(after.splitlines()[-1])
        self.assertEqual((last["released"], last["experiment"], last["seeds"], last["reason"], last["ts"]),
                         (True, "e1", [11, 12], "launcher died", "T"))
        self.assertEqual(sp.load_ledger(self.ledger), {})
        self.assertEqual(sp.draw(self.pool, self.ledger, "e1", H1, 2), [11, 12])
        self.assertEqual(sorted(sp.load_ledger(self.ledger)), [11, 12])

    def test_release_refused_when_arm_started(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 2)
        for name in ("level.x-12", "start-level.x-12.log"):
            ed = os.path.join(self.d, "exp-e1")
            os.makedirs(ed, exist_ok=True)
            p = os.path.join(ed, name)
            os.makedirs(p) if not name.endswith(".log") else open(p, "w").close()
            n = len(open(self.ledger).readlines())
            with self.assertRaises(sp.Refused):
                self.rel()
            self.assertEqual(len(open(self.ledger).readlines()), n)
            os.rmdir(p) if os.path.isdir(p) else os.remove(p)
        # a number that merely contains the seed does not count
        os.makedirs(os.path.join(self.d, "exp-e1", "level.x-112"))
        self.assertEqual(self.rel(), [11, 12])

    def test_release_refused_cases(self):
        with self.assertRaises(sp.Refused):  # no ledger
            self.rel()
        sp.draw(self.pool, self.ledger, "e1", H1, 1)
        for kw in ({"reason": ""}, {"reason": "  "}, {"exp": "nope"}, {"procs": lambda e: ["42"]}):
            with self.assertRaises(sp.Refused):
                self.rel(**kw)
        self.assertEqual(len(open(self.ledger).readlines()), 1)
        self.rel()
        with self.assertRaises(sp.Refused):  # already released
            self.rel()

    def test_running_launcher_detected(self):
        proc = os.path.join(self.d, "proc", "77")
        os.makedirs(proc)
        open(os.path.join(proc, "cmdline"), "wb").write(b"tools/agentrun.sh\0x\0--\0run\0e1\0")
        self.assertEqual(sp.running_launchers("e1", proc=os.path.join(self.d, "proc")), ["77"])
        self.assertEqual(sp.running_launchers("e2", proc=os.path.join(self.d, "proc")), [])

    def test_old_style_readers_ignore_release_line(self):
        sp.draw(self.pool, self.ledger, "e1", H1, 1)
        self.rel()
        sp.draw(self.pool, self.ledger, "e2", H2, 1)
        # the reader pattern of exp/report.py and armsdb.py: json lines, look up by .get("seed")
        rows = [json.loads(l) for l in open(self.ledger)]
        self.assertEqual([r.get("seed") for r in rows], [11, None, 11])

    def test_cli_release(self):
        sp.draw(self.pool, self.ledger, "zz-seedpooltest-exp", H1, 1)
        import subprocess
        base = [sys.executable, "-I", os.path.join(HERE, "seedpool.py"), "release-unstarted", "zz-seedpooltest-exp", "--ledger", self.ledger, "--root", self.d]
        r = subprocess.run(base, capture_output=True, text=True)
        self.assertEqual(r.returncode, 1)  # no --reason
        r = subprocess.run(base + ["--reason", "died", "--dry-run"], capture_output=True, text=True)
        self.assertEqual((r.returncode, r.stdout.strip()), (0, "would release 11"))

    def test_real_pool_is_registered_and_400(self):
        pool = sp.load_pools(sp.pool_files())
        self.assertEqual(len(pool), 400)


if __name__ == "__main__":
    unittest.main()
