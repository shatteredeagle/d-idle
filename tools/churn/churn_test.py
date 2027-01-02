#!/usr/bin/env python3
"""Offline test of churn.py on the synthetic bot.log fixture (no game, no zstd needed)."""
import os
import unittest

import churn

FIX = os.path.join(os.path.dirname(os.path.abspath(__file__)), "testdata", "synthetic.bot.log")


class ChurnTest(unittest.TestCase):
    def test_selftest(self):
        churn.selftest()

    def test_panel_text_runs(self):
        txt = churn.panel_text({"g": [(FIX, churn.scan(FIX)["panel"])]})
        self.assertIn("POOLED", txt)
        self.assertIn("staged", txt)


if __name__ == "__main__":
    unittest.main()
