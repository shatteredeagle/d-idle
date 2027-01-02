#!/usr/bin/env python3
"""Tests for decisionbudget.py on a synthetic, git-free tree. Run: python3 -I tools/ci/test_decisionbudget.py"""
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import decisionbudget as D  # noqa: E402


def knobs_md(rows):
    return "x\n<!-- knobdump:begin -->\n| key | default |\n|---|---|\n" + "".join("| %s | %s | r |\n" % r for r in rows) + "<!-- knobdump:end -->\n"


class Tree:
    def __init__(self):
        self.d = tempfile.TemporaryDirectory()
        self.root = self.d.name

    def put(self, rel, text):
        p = os.path.join(self.root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "w") as f:
            f.write(text if isinstance(text, str) else json.dumps(text))

    def base(self):
        self.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5")]))
        self.put("internal/boss/encounters.json", {"x": 1, "y": [2, 3.5, True], "note": 7, "evidenceN": 4, "s": "str"})
        self.put("internal/combat/classdata/profiles.json", {"p": {"drink": 75, "source": 9}})
        self.put("data/darklaunch/a.b.json", {"status": "dark"})
        self.put("data/darklaunch/e.f.json", {"status": "by_design"})
        self.put("data/darklaunch/g.h.json", {"status": "retired"})
        self.put("tools/provingground/arm.json", {"arms": [{"knobs": {"a.b": 1, "c.d": 0.9, "zz.zz": 1}}]})
        self.put("internal/bot/x.go", "package bot\n"
                 "func f() {\n\tr.d.Town.ToTown(ctx)\n\tr.do(ctx, r.d.Town.ToTown)\n\t// r.d.Town.ToTown(ctx)\n"
                 "\tx := \"//\"; r.d.Town.ToTown(ctx) // Town.ToTown\n}\nconst k = 5\n")
        self.put("internal/bot/x_test.go", "package bot\nr.d.Town.ToTown(ctx)\nconst t = 1\n")
        return self

    def count(self):
        return D.count_all(self.root)


class Counters(unittest.TestCase):
    def setUp(self):
        self.t = Tree().base()
        self.cur = self.t.count()

    def tearDown(self):
        self.t.d.cleanup()

    def test_k(self):
        self.assertEqual(self.cur["K"]["count"], 2)

    def test_d_skips_keys_and_splits_types(self):
        g = self.cur["D"]["groups"]
        self.assertEqual((g["boss"]["numeric"], g["boss"]["boolean"]), (3, 1))
        self.assertEqual(g["classdata_profiles"]["leaves"], 1)
        self.assertEqual(g["classdata_other"]["leaves"], 0)

    def test_l_ledger_and_arm_pins(self):
        L = self.cur["L"]
        self.assertEqual((L["dark"], L["by_design"], L["arm_overrides"], L["arm_default_pins"]), (1, 1, 2, 1))
        self.assertEqual(L["total"], 3)

    def test_s_to_town_counts_value_and_call_not_comments_or_tests(self):
        site = {s["name"]: s for s in self.cur["S"]["sites"]}["to_town_calls_bot"]
        self.assertEqual(site["count"], 3)

    def test_s_literals_exclude_tests(self):
        self.assertEqual(self.cur["S"]["literals"]["packages"]["bot"], 1)

    def test_deterministic(self):
        self.assertEqual(D.dumps(self.cur), D.dumps(self.t.count()))
        self.assertNotIn(self.t.root, D.dumps(self.cur))


class Compare(unittest.TestCase):
    def test_added_knob_row_moves_k_above_baseline(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        base = t.count()
        self.assertEqual(D.compare(base, t.count()), [])
        t.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5"), ("e.f", "2")]))
        cur = t.count()
        self.assertEqual(cur["K"]["count"], base["K"]["count"] + 1)
        self.assertEqual(D.compare(base, cur), ["K 3 > baseline 2"])

    def test_credit_is_no_finding(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        base = t.count()
        t.put("docs/knobs.md", knobs_md([("a.b", "1")]))
        self.assertEqual(D.compare(base, t.count()), [])

    def test_new_site_and_data_leaf_are_findings(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        base = t.count()
        t.put("internal/bot/y.go", "package bot\nfunc g() {\n\tr.d.Town.ToTown(ctx)\n}\n")
        t.put("internal/boss/scriptlines.json", {"z": 1})
        out = D.compare(base, t.count())
        self.assertIn("S.to_town_calls_bot 4 > baseline 3", out)
        self.assertIn("D.boss 5 > baseline 4", out)


class Main(unittest.TestCase):
    def test_write_then_check_then_strict(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        self.assertEqual(D.main(["--root", t.root, "--write"]), 0)
        self.assertEqual(D.main(["--root", t.root, "--strict"]), 0)
        t.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5"), ("e.f", "2")]))
        self.assertEqual(D.main(["--root", t.root]), 0)  # report-only
        self.assertEqual(D.main(["--root", t.root, "--strict"]), 1)


DEC = "# d\n\n## Current truth (x)\n\n- a\n%s\n## Later\n\n%s\n"


class Rule6AndCredit(unittest.TestCase):
    def test_exemption_read_only_inside_current_truth(self):
        line = "- BUDGET-EXEMPT: card=mycard counter=K"
        self.assertEqual(D.exemptions(DEC % (line, "")), [("mycard", "K")])
        self.assertEqual(D.exemptions(DEC % ("", line)), [])  # appended outside the guarded block: ignored
        self.assertEqual(D.exemptions("no heading\n" + line), [])

    def test_covered(self):
        self.assertTrue(D.covered("D.boss", "D"))
        self.assertTrue(D.covered("K", "K"))
        self.assertFalse(D.covered("KX", "K"))
        self.assertFalse(D.covered("D.boss", "D.bo"))

    def test_strict_waived_only_by_own_card(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        D.main(["--root", t.root, "--write"])
        t.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5"), ("e.f", "2")]))
        args = ["--root", t.root, "--strict", "--branch", "agent/mycard"]
        self.assertEqual(D.main(args), 1)
        t.put("docs/decisions.md", DEC % ("- BUDGET-EXEMPT: card=other counter=K", ""))
        self.assertEqual(D.main(args), 1)
        t.put("docs/decisions.md", DEC % ("", "- BUDGET-EXEMPT: card=mycard counter=K"))
        self.assertEqual(D.main(args), 1)  # outside the guarded block
        t.put("docs/decisions.md", DEC % ("- BUDGET-EXEMPT: card=mycard counter=K", ""))
        self.assertEqual(D.main(args), 0)
        t.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5")]))
        t.put("internal/boss/scriptlines.json", {"z": 1})
        self.assertEqual(D.main(args), 1)  # a different counter is not covered

    def test_credit_lowers_and_never_raises(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        D.main(["--root", t.root, "--write"])
        before = D.gated(json.load(open(os.path.join(t.root, D.BASELINE))))
        t.put("docs/knobs.md", knobs_md([("a.b", "1")]))
        self.assertEqual(D.main(["--root", t.root, "--credit"]), 0)
        after = D.gated(json.load(open(os.path.join(t.root, D.BASELINE))))
        self.assertEqual((before["K"], after["K"]), (2, 1))
        t.put("docs/knobs.md", knobs_md([("a.b", "1"), ("c.d", "0.5")]))
        self.assertEqual(D.main(["--root", t.root, "--credit"]), 1)
        self.assertEqual(D.gated(json.load(open(os.path.join(t.root, D.BASELINE))))["K"], 1)

    def test_outcome_cap_exemption_test(self):
        t = Tree().base()
        self.addCleanup(t.d.cleanup)
        before = D.gated(t.count())
        t.put("docs/knobs.md", knobs_md([("a.b", "1")]))
        cur = t.count()
        self.assertEqual(D.outcome_cap_exempt(before, cur, ["oracle:d2ddet"])[0], True)
        self.assertFalse(D.outcome_cap_exempt(before, cur, ["unit-only"])[0])  # no golden or differential proof
        t.put("internal/boss/scriptlines.json", {"z": 1})
        self.assertFalse(D.outcome_cap_exempt(before, t.count(), ["oracle:x"])[0])  # a counter went up
        self.assertFalse(D.outcome_cap_exempt(None, cur, ["oracle:x"])[0])


if __name__ == "__main__":
    unittest.main()
