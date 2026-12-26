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

    def test_real_pool_is_registered_and_400(self):
        pool = sp.load_pools(sp.pool_files())
        self.assertEqual(len(pool), 400)


if __name__ == "__main__":
    unittest.main()
