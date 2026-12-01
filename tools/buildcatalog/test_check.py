import copy
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check  # noqa: E402

GOOD = {
    "id": "sorceress-example", "class": "sorceress", "name": "Example Build", "aliases": ["ex"],
    "summary": "A short own-words summary.", "roles": ["leveling", "farm"], "versions": ["both_same"],
    "difficulty_focus": ["normal", "hell"], "tags": ["caster", "cold"], "leveling_viability": 3,
    "bot_suitability": {"score": 4, "notes": "simple rotation"}, "gear_dependence": "medium",
    "respec": "one", "online_clvl": 85,
    "leveling_path": [{"clvl_from": 1, "clvl_to": 12, "skills": ["Ice Bolt"], "note": "early"}],
    "endgame_allocation": {"Blizzard": 20},
    "stats": {"strength": "to gear", "dexterity": "none", "vitality": "rest", "energy": "none"},
    "key_gear": ["Enigma"], "runewords": [{"name": "Enigma", "ladder_only": False}],
    "mercenary": "Act 2 Defiance", "strengths": ["fast"], "weaknesses": ["cold immune"],
    "blocked_skills_needed": [],
    "sources": [{"name": "Guide", "url": "https://example.com/g", "type": "fullguide",
                 "accessed": "2026-11-30", "version": "both"}],
    "confidence": "CONSENSUS",
}


def mut(**kw):
    e = copy.deepcopy(GOOD)
    for k, v in kw.items():
        if v is None:
            del e[k]
        else:
            e[k] = v
    return e


class T(unittest.TestCase):
    def test_good(self):
        self.assertEqual(check.validate_entry(GOOD, "sorceress"), [])

    def test_bad(self):
        cases = [mut(tags=["nope"]), mut(summary="x" * 301), mut(leveling_viability=6), mut(id="paladin-x"),
                 mut(name=None), mut(extra=1), mut(sources=[]), mut(confidence="MAYBE"),
                 mut(runewords=[{"name": "A"}]),
                 mut(sources=[dict(GOOD["sources"][0], accessed="2026-13-01")]),
                 mut(mercenary="http://box.lan.example"), mut(bot_suitability={"score": 9, "notes": ""}),
                 mut(blocked_skills_needed=["Charge (blocked in capabilities.json)"]),
                 mut(leveling_path=[{"clvl_from": 12, "clvl_to": 20, "skills": ["A"], "note": ""},
                                    {"clvl_from": 1, "clvl_to": 12, "skills": ["B"], "note": ""}])]
        for c in cases:
            self.assertTrue(check.validate_entry(c, "sorceress"), c)

    def test_blocked_wording(self):
        ok = mut(blocked_skills_needed=["Charge: blocked", "Whirlwind: no driver", "Holy Shield: prerequisite Charge"])
        self.assertEqual(check.validate_entry(ok, "sorceress"), [])

    def test_class_mismatch(self):
        self.assertTrue(check.validate_entry(GOOD, "amazon"))

    def test_catalog_and_index(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            self.assertEqual(check.main(["--index", "--check-index"], d), 0)
            (d / "sorceress.json").write_text(json.dumps([GOOD]))
            self.assertEqual(check.main(["--check-index"], d), 1)  # stale
            self.assertEqual(check.main(["--index", "--check-index"], d), 0)
            self.assertIn("sorceress-example", (d / "INDEX.md").read_text())
            (d / "amazon.json").write_text(json.dumps([dict(GOOD, **{"class": "amazon"})]))
            self.assertEqual(check.main([], d), 1)  # id prefix and duplicate

    def test_duplicate(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            (d / "sorceress.json").write_text(json.dumps([GOOD, GOOD]))
            _, errs = check.load(d)
            self.assertTrue(any("duplicate" in e for e in errs))


if __name__ == "__main__":
    unittest.main()
