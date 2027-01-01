#!/usr/bin/env python3
"""Tests for stallreplay.py on synthetic rows: python3 -I tools/provingground/stallreplay_test.py"""
import os, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import stallreplay as s


def row(i, xp=100, gold=50, kills=10, state="other", **kw):
    r = {"age": i, "clvl": 5, "xp": xp, "gold": gold, "kills": kills, "state": state, "area": 2, "input": i * 30,
         "restarts": 0, "arrivals": 0, "step": ""}
    r.update(kw)
    return r


class T(unittest.TestCase):
    def test_progress_resets(self):
        rows = [row(i, xp=100 + i) for i in range(200)]
        self.assertIsNone(s.detect(rows, 30, 0, "lines", 60, {0, 1, 2}))

    def test_fires_after_window(self):
        rows = [row(i, xp=100 + min(i, 50)) for i in range(200)]
        fire, last, why = s.detect(rows, 30, 0, "lines", 60, {0, 1, 2})
        self.assertEqual((last, fire, why), (50, 80, "active"))

    def test_wait_is_exempt_until_bound(self):
        rows = [row(i, state="waiting", step="Paused") for i in range(300)]
        self.assertIsNone(s.detect(rows, 30, 0, "lines", 60, {0, 1, 2}))
        fire, _, why = s.detect(rows, 30, 180, "lines", 60, {0, 1, 2})
        self.assertEqual(why, "wait")
        self.assertEqual(fire, 180)

    def test_classes(self):
        wait = [row(i, state="waiting", input=0) for i in range(60)]
        self.assertEqual(s.classify(wait, 0, 59), "POVERTY")
        churn = [row(i, restarts=i // 3, arrivals=i) for i in range(60)]
        self.assertEqual(s.classify(churn, 0, 59), "CHURN")
        hot = [row(i) for i in range(60)]
        self.assertEqual(s.classify(hot, 0, 59), "LIVELOCK")
        frozen = [row(i, input=7) for i in range(60)]
        self.assertEqual(s.classify(frozen, 0, 59), "FROZEN")

    def test_age_clock_jumps(self):
        rows = [row(i) for i in range(70)] + [row(70 + 500)]
        self.assertIsNotNone(s.detect(rows, 30, 0, "age", 60, {0, 1, 2}))


if __name__ == "__main__":
    unittest.main()
