import shutil
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import gen  # noqa: E402

CAPS = {"skills": {"Zeal": {"delivery": {"purpose": "damage", "use": {"target": "unit", "press": "repeat"}, "driver": "attack"}},
                   "Lightning": {"delivery": {"purpose": "damage", "use": {"target": "unit", "press": "tap"}, "driver": "attack"}}},
        "generic": {}}
PROFILES = [{"class": "paladin", "bands": [{"attack": ["Zeal"]}], "avoid": ["Sacrifice"]},
            {"class": "sorceress", "build": "lightning", "bands": [{"attack": ["Lightning"]}]}]
PROVEN = {"rows": [{"skill": "Zeal", "scenario": "s1", "backend": "d2d", "date": "2026-11-29"}]}
EV = {"friends": {"source": "x", "builds": [["paladin", ""]]},
      "skills": [{"class": "sorceress", "skill": "Lightning", "status": "broken", "text": "broken on d2d"}]}


class MatrixTest(unittest.TestCase):
    def rows(self):
        return gen.build({"Zeal": "experimental", "Lightning": "experimental"}, CAPS, PROFILES, PROVEN, EV)

    def test_proof_tier_and_friends(self):
        by = {(r["class"], r["skill"]): r for r in self.rows()}
        z = by[("paladin", "Zeal")]
        self.assertEqual(z["proof"], "s1 (2026-11-29)")
        self.assertTrue(z["friend"])
        lt = by[("sorceress", "Lightning")]
        self.assertEqual(lt["tier"], "blocked-candidate")
        self.assertEqual(lt["proof"], "missing")
        self.assertEqual(lt["who"], "ours")
        self.assertTrue(by[("paladin", "Sacrifice")]["avoided"])

    def test_cards_skip_avoided_and_proven(self):
        c = gen.cards(self.rows())
        self.assertEqual(list(c), [("sorceress", "lightning", False)])

    def test_page_is_current(self):
        if not shutil.which("go"):
            self.skipTest("no go toolchain for capgen -tiers")
        self.assertEqual(gen.main(["--check"]), 0)


if __name__ == "__main__":
    unittest.main()
