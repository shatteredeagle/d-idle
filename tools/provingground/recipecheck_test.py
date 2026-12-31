#!/usr/bin/env python3
"""Tests for recipecheck.py: fixtures only, no game, no slot. Run: python3 -I tools/provingground/recipecheck_test.py"""
import copy
import json
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import recipecheck as rc  # noqa: E402

ARMS = """allow bot.deathPauseResumeMin
arm pal-c ROW bot.deathPauseResumeMin=30
arm pal-d1 ROW bot.deathPauseResumeMin=30,new.knob=1 declared=new.knob
"""
BASE = {
    "version": "didle.recipe/1", "night": "t", "pin": "a" * 40, "window_min": 480, "pace": 10.0,
    "groups": [
        {"id": "C", "kind": "control", "class": "paladin", "row": "ROW", "arm": "pal-c", "seeds": [1, 2],
         "cap_virtual_min": 4500, "stop_at_read": 600, "sentinels": 1},
        {"id": "D1", "kind": "dark", "class": "paladin", "row": "ROW", "arm": "pal-d1", "knob": "new.knob",
         "control": "C", "seeds": [3, 4], "cap_virtual_min": 4500, "stop_at_read": 600, "sentinels": 1},
    ],
}


class Args:
    pass


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        os.makedirs(os.path.join(self.d, "data/seeds"))
        self.reg(1, 2, 3, 4, 5)
        self.a = Args()
        self.a.arms = os.path.join(self.d, "arms.txt")
        open(self.a.arms, "w").write(ARMS)
        os.makedirs(os.path.join(self.d, "scen"))
        json.dump({"scenarios": [{"id": "ROW", "trigger": {"knobs": {}}}]}, open(os.path.join(self.d, "scen/s.json"), "w"))
        self.a.scenarios = os.path.join(self.d, "scen")
        self.a.tree = self.d
        self.a.ledger = []

    def reg(self, *seeds):
        json.dump({"seeds": list(seeds[:1]), "x": {"seeds": {"a": list(seeds[1:])}}}, open(os.path.join(self.d, "data/seeds/heldout.json"), "w"))

    def ledger(self, *rows):
        p = os.path.join(self.d, "ledger.jsonl")
        open(p, "w").write("\n".join(json.dumps(r) for r in rows) + "\n")
        self.a.ledger = [p]

    def run_check(self, rec):
        return rc.check(rec, self.a)[0]

    def test_ok(self):
        self.assertEqual(self.run_check(copy.deepcopy(BASE)), [])

    def test_mixed_pins(self):
        r = copy.deepcopy(BASE)
        r["groups"][1]["pin"] = "b" * 40
        self.assertTrue(any("mixed pins" in b for b in self.run_check(r)))

    def test_undeclared_knob(self):
        r = copy.deepcopy(BASE)
        r["groups"][1]["arm"] = "pal-c"
        bad = self.run_check(r)
        self.assertTrue(any("does not carry knob" in b for b in bad))
        open(self.a.arms, "a").write("arm rogue ROW some.other=1\n")
        r["groups"][1].update(arm="rogue", knob="some.other")
        self.assertTrue(any("not in row ROW trigger.knobs" in b for b in self.run_check(r)))

    def test_two_knobs_and_control(self):
        r = copy.deepcopy(BASE)
        r["groups"][1]["knob"] = "a.b,c.d"
        self.assertTrue(any("exactly one knob" in b for b in self.run_check(r)))
        r = copy.deepcopy(BASE)
        r["groups"][1]["control"] = "nope"
        self.assertTrue(any("shared control" in b for b in self.run_check(r)))

    def test_spent_seed(self):
        self.ledger({"scenario": "ROW", "seed": 3}, {"scenario": "OTHER", "seed": 4})
        bad = self.run_check(copy.deepcopy(BASE))
        self.assertTrue(any("seed 3 already spent" in b for b in bad))
        self.assertFalse(any("seed 4" in b for b in bad))

    def test_not_enough_unspent(self):
        r = copy.deepcopy(BASE)
        r["groups"][0]["seeds"] = 4
        r["groups"][1]["seeds"] = 4
        self.assertTrue(any("only" in b and "exist" in b for b in self.run_check(r)))

    def test_unregistered_and_repeated_seed(self):
        r = copy.deepcopy(BASE)
        r["groups"][0]["seeds"] = [1, 99]
        r["groups"][1]["seeds"] = [1, 4]
        bad = self.run_check(r)
        self.assertTrue(any("99 is not in the register" in b for b in bad))
        self.assertTrue(any("used twice" in b for b in bad))

    def test_report_counts(self):
        self.ledger({"scenario": "ROW", "seed": 1})
        lines, _ = rc.seed_report(BASE, {1, 2, 3, 4, 5}, rc.load_spent(self.a.ledger))
        self.assertIn("spent 1, unspent 4", lines[0])

    def test_budget(self):
        r = copy.deepcopy(BASE)
        r["groups"][0]["cap_virtual_min"] = 6000
        bad = self.run_check(r)
        self.assertTrue(any("6000-minute rows need an earned save" in b for b in bad))
        r["groups"][0].update(cap_virtual_min=5000)
        self.assertTrue(any("exceeds window" in b for b in self.run_check(r)))
        r["groups"][0].update(cap_virtual_min=7000, start="earned-save", stop_at_read=600)
        self.assertTrue(any("exceeds window" in b for b in self.run_check(r)))
        r["groups"][0].update(cap_virtual_min=4000)
        self.assertEqual(self.run_check(r), [])

    def test_sentinel_and_read(self):
        r = copy.deepcopy(BASE)
        r["groups"][0]["sentinels"] = 0
        r["groups"][1]["stop_at_read"] = 9000
        bad = self.run_check(r)
        self.assertTrue(any("sentinels" in b for b in bad))
        self.assertTrue(any("beyond cap" in b for b in bad))

    def test_register_missing_is_unverified(self):
        os.remove(os.path.join(self.d, "data/seeds/heldout.json"))
        bad = self.run_check(copy.deepcopy(BASE))
        self.assertTrue(any(b.startswith("UNVERIFIED") for b in bad))

    def test_shipped_example_parses(self):
        rec = json.load(open(os.path.join(HERE, "recipes/example.json")))
        self.assertEqual(rec["version"], "didle.recipe/1")



class PoolT(T):
    """Weekly pool (card labpool): a drawn seed checks OK, a spent or undrawn one is refused."""

    def setUp(self):
        super().setUp()
        os.makedirs(os.path.join(self.d, "data/seeds/heldout.d"))
        json.dump({"labpool-t": {"registered_before_any_run": True, "seeds": [101, 102, 103, 104]}},
                  open(os.path.join(self.d, "data/seeds/heldout.d/labpool-t.json"), "w"))
        self.a.seed_ledger = os.path.join(self.d, "seed-ledger.jsonl")
        self.rec = copy.deepcopy(BASE)
        self.rec["manifest"] = "c" * 16
        self.rec["groups"][0]["seeds"] = [101, 102]
        self.rec["groups"][1]["seeds"] = [103]

    def draw(self, exp, manifest, rows):
        with open(self.a.seed_ledger, "a") as f:
            for s in rows:
                f.write(json.dumps({"seed": s, "experiment": exp, "manifest": manifest, "pool": "labpool-t"}) + "\n")

    def test_drawn_seeds_ok(self):
        self.draw("e1", "c" * 16, [101, 102, 103])
        self.assertEqual(self.run_check(self.rec), [])

    def test_undrawn_pool_seed_refused(self):
        self.draw("e1", "c" * 16, [101, 102])
        self.assertTrue(any("pool seed 103 was not drawn" in b for b in self.run_check(self.rec)))

    def test_seed_spent_by_another_experiment(self):
        self.draw("e1", "c" * 16, [101, 102])
        self.draw("other", "d" * 16, [103])
        bad = self.run_check(self.rec)
        self.assertTrue(any("pool seed 103 was drawn by experiment other" in b for b in bad))
        self.assertFalse(any("101" in b for b in bad))

    def test_pool_seed_not_given_to_a_count(self):
        r = copy.deepcopy(BASE)
        r["groups"][0]["seeds"] = 3
        r["groups"][1]["seeds"] = 2
        self.assertEqual(self.run_check(r), [])
        self.reg(1, 2, 3, 4, 5, 6)
        os.remove(os.path.join(self.d, "data/seeds/heldout.d/labpool-t.json"))
        json.dump({"labpool-t": {"registered_before_any_run": True, "seeds": [1, 2, 3, 4, 5, 6]}},
                  open(os.path.join(self.d, "data/seeds/heldout.d/labpool-t.json"), "w"))
        self.assertTrue(any("only" in b and "exist" in b for b in self.run_check(r)))

    def test_unregistered_seed_still_refused(self):
        self.draw("e1", "c" * 16, [101, 102, 103])
        self.rec["groups"][0]["seeds"] = [101, 999]
        self.assertTrue(any("999 is not in the register" in b for b in self.run_check(self.rec)))

    def test_unregistered_pool_file(self):
        json.dump({"labpool-t": {"seeds": [101]}}, open(os.path.join(self.d, "data/seeds/heldout.d/labpool-t.json"), "w"))
        self.assertTrue(any("seed pool" in b for b in self.run_check(self.rec)))


if __name__ == "__main__":
    unittest.main()
