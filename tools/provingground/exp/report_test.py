#!/usr/bin/env python3
"""Tests for report.py with tiny fake folders for both layouts. Run: python3 -I tools/provingground/exp/report_test.py"""
import json
import os
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import report  # noqa: E402


def w(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        f.write(text)


def run(d, name, seed, status, killed, label="Earned", rc="0", cancels=(), row="", extra="", writes=0, stopped=""):
    w(d + "/%s/RUN.txt" % name, "tip 1234567890abcdef\nrow %s seed %d\nstart x\n%s%s" % (row, seed, extra, ("rc %s\n" % rc) if rc else ""))
    if status is None:
        return
    w(d + "/%s/out/results.json" % name, json.dumps({"results": [{"status": status, "reason": "boss_killed: x", "seed": seed,
        "official": {"label": label, "bot_commit": "abcdef1234", "stopped_on": stopped},
        "asserts": [{"kind": "boss_killed", "ok": killed}]}]}))
    w(d + "/%s/out/ledger.jsonl" % name, json.dumps({"run_label": "Unverified", "writes_after_start": writes}) + "\n")
    lines = ['{"msg":"boss run","boss":"Andariel","killed":%s}' % ("true" if killed else "false")]
    lines += ['{"msg":"boss run cancelled from outside","boss":"Andariel","cause":"bot: %s"}' % c for c in cancels]
    w(d + "/%s/out/x.bot.log" % name, "\n".join(lines) + "\n")


class T(unittest.TestCase):
    def setUp(self):
        self.t = tempfile.TemporaryDirectory()
        self.addCleanup(self.t.cleanup)
        report.SEED_LEDGER = self.t.name + "/none.jsonl"
        report.HELDOUT = self.t.name + "/heldout"
        w(report.HELDOUT + "/db.json", json.dumps({"doorbench": {"registered_before_any_run": True, "seeds": {"baseline": [7500, 7501], "slot2": [7510]}}}))

    def test_night(self):
        d = self.t.name + "/night"
        w(d + "/MANIFEST.json", json.dumps({"pin": "p" * 40}))
        w(d + "/MANIFEST.sha256", "a" * 64 + "\n")
        w(d + "/seeds.json", json.dumps({"andyrecert_g1": {"seeds": {"manifest": [1, 2, 3]}}}))
        w(d + "/ARM.txt", "arm trt\nseed 1\n\narm ctl\nseed 2\n\narm ctl\nseed 3\n")
        w(report.SEED_LEDGER, json.dumps({"seed": 2, "experiment": "e1"}) + "\n")
        run(d, "row-1", 1, "GREEN", True, row="r")
        run(d, "row-2", 2, None, None, rc="", extra="CAPPED\n")
        rep = report.collect(d, "Andariel")
        by = {r["seed"]: r for r in rep["rows"]}
        self.assertEqual(rep["manifest"], "a" * 12)
        self.assertEqual(by[1]["group"], "trt")
        self.assertEqual(by[1]["seed_source"], "registered block manifest (seeds.json)")
        self.assertEqual(by[1]["label"], "Earned")
        self.assertEqual(by[2]["verdict"], "running")
        self.assertEqual(by[2]["seed_source"], "pool draw e1 line 1")
        self.assertIn("CAPPED", by[2]["markers"])
        self.assertEqual([p["seed"] for p in rep["pending"]], [3])
        g = report.groups(rep)
        self.assertEqual((g["trt"]["kills"], g["trt"]["done"], g["ctl"]["running"]), (1, 1, 1))
        self.assertIn("not started", report.render(rep))

    def test_doorbench(self):
        d = self.t.name + "/db"
        run(d, "k-baseline-7500", 7500, "RED", False, cancels=["town trip due", "safety town-portal", "town trip due"], rc="3",
            row="r class C seed 7500 key k variant baseline", stopped="first_fight_loss (death)")
        run(d, "k-slot2-7510", 7510, "GREEN", True, row="r class C seed 7510 key k variant slot2", writes=2)
        run(d, "k-baseline-7501", 7501, "RED", False, rc="3", row="r class C seed 7501 key k variant baseline")
        run(d, "k-baseline-7999", 7999, "RED", False, rc="3", row="r class C seed 7999 key k variant baseline")
        rep = report.collect(d, "Andariel")
        by = {r["seed"]: r for r in rep["rows"]}
        self.assertEqual(rep["manifest"], "none (door bench)")
        self.assertEqual(by[7500]["seed_source"], "registered block doorbench/baseline")
        self.assertEqual(by[7510]["seed_source"], "registered block doorbench/slot2")
        self.assertEqual(by[7999]["seed_source"], "unregistered")
        self.assertEqual(by[7510]["writes"], 2)
        self.assertTrue(by[7500]["died"])
        self.assertEqual(by[7500]["cancels"], {"town trip due": 2, "safety town-portal": 1})
        self.assertNotIn("rc 3", by[7500]["markers"])
        g = report.groups(rep)
        self.assertEqual((g["baseline"]["runs"], g["baseline"]["kills"], g["baseline"]["deaths"]), (3, 0, 1))
        self.assertEqual(g["slot2"]["kills"], 1)
        self.assertIn("town trip due 0.67", report.render(rep))

    def test_cli_json_and_empty(self):
        d = self.t.name + "/db"
        run(d, "k-v-7500", 7500, "GREEN", True, row="r key k variant v")
        p = subprocess.run([sys.executable, "-I", os.path.join(HERE, "report.py"), "--json", d], capture_output=True, text=True,
                           env=dict(os.environ, SEEDPOOL_LEDGER=self.t.name + "/none.jsonl"))
        self.assertEqual(p.returncode, 0, p.stderr)
        self.assertEqual(json.loads(p.stdout)["groups"]["v"]["kills"], 1)
        os.makedirs(self.t.name + "/empty")
        self.assertEqual(report.main([self.t.name + "/empty"]), 2)


if __name__ == "__main__":
    unittest.main()
