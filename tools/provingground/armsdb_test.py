"""Unit test for armsdb on a tiny synthetic corpus: python3 -m unittest tools/provingground/armsdb_test.py"""
import json
import os
import sqlite3
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import armsdb  # noqa: E402


def minute(age, clvl, kills, deaths, gold, ammo):
    return json.dumps({"msg": "minute", "age": age, "clvl": clvl, "area": 2, "step": "Fighting in X", "xp": age,
                       "kills": kills, "deaths": deaths, "gold": gold, "ammo": ammo}, separators=(",", ":"))


class ArmsdbTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        root = self.tmp.name
        ed = os.path.join(root, "exp-t")
        out = os.path.join(ed, "arm-1", "out")
        os.makedirs(out)
        open(os.path.join(ed, "ARM.txt"), "w").write(
            "experiment t\nmanifest sha256 abc\nclaim test claim\npin deadbeef\ntree /x\n\narm a\nrow r1\nclass Amazon\n"
            "seed 7\nknobs k=1\nANDY_CAP_VMIN 10\nsentinel no\n")
        json.dump({"results": [{"id": "r1", "class": "Amazon", "seed": 7, "status": "GREEN", "virtual_min": 5.5,
                                "official": {"verdict": "GREEN", "bot_commit": "d07", "load_start": 1.5},
                                "asserts": [{"kind": "boss_killed", "ok": True, "want": "w", "got": "g"}]}]},
                  open(os.path.join(out, "results.json"), "w"))
        open(os.path.join(out, "ledger.jsonl"), "w").write(json.dumps({"run_label": "Earned", "writes_after_start": 0}) + "\n")
        lines = [minute(1, 1, 1, 0, 100, "5"), minute(2, 2, 5, 0, 50, "0"), minute(3, 2, 6, 0, 40, "0"),
                 json.dumps({"msg": "character died", "killer": "Z"}, separators=(",", ":")), minute(4, 3, 9, 1, 90, "0"),
                 minute(300, 4, 20, 1, 200, "7"),
                 '{"msg":"combat no bound attack skill, swinging the basic attack"}',
                 '{"msg":"last line repeated","line":"combat no bound attack skill, swinging the basic attack","times":4}',
                 json.dumps({"msg": "killtime", "monster": "Andariel"}, separators=(",", ":"))]
        open(os.path.join(out, "r1_Amazon_7.bot.log"), "w").write("\n".join(lines) + "\n")
        open(os.path.join(root, "seed-ledger.jsonl"), "w").write(json.dumps({"seed": 7, "experiment": "t", "pool": "p"}) + "\n")
        self.root, self.db = root, os.path.join(root, "arms.sqlite")
        armsdb.build(root, self.db, ["exp-t"])
        self.c = sqlite3.connect(self.db)

    def tearDown(self):
        self.c.close()
        self.tmp.cleanup()

    def one(self, q):
        return self.c.execute(q).fetchall()

    def test_tables(self):
        self.assertEqual(self.one("select version from schema_version"), [(armsdb.SCHEMA_VERSION,)])
        self.assertEqual(self.one("select status, ledger_label, writes_after_start, bot_commit, load_start, minutes, "
                                  "no_bound_attack, no_bound_collapsed from arm"), [("GREEN", "Earned", 0, "d07", 1.5, 5, 1, 4)])
        self.assertEqual(self.one("select kind, ok from assertion"), [("boss_killed", 1)])
        self.assertEqual(self.one("select seed, pool from seed_ledger"), [(7, "p")])
        self.assertEqual(self.one("select pin, knobs, cap_vmin, seed from manifest"), [("deadbeef", "k=1", 10, 7)])
        self.assertEqual(self.one("select count(*) from arm where source is null or source=''"), [(0,)])

    def test_marks_and_stretch(self):
        # mark 250 is the last minute line with age <= 250: age 4, clvl 3, kills 9, deaths 1
        self.assertEqual(self.one("select clvl, kills, deaths from v_at where mark=250"), [(3, 9, 1)])
        self.assertEqual(self.one("select clvl, kills, deaths from v_at where mark=1000"), [(4, 20, 1)])
        self.assertEqual(self.one("select count(*) from minute where ammo=0"), [(3,)])
        self.assertEqual(self.one("select stretch from v_stretch"), [(2,)])  # the third 0-arrow minute has 90 gold

    def test_events(self):
        self.assertEqual(self.one("select kind, minute_idx from event order by seq"),
                         [("died", 3), ("andariel_killtime", 5)])

    def test_idempotent_and_readonly(self):
        armsdb.build(self.root, self.db, ["exp-t"])
        self.assertEqual(sqlite3.connect(self.db).execute("select count(*) from arm").fetchone(), (1,))


if __name__ == "__main__":
    unittest.main()
