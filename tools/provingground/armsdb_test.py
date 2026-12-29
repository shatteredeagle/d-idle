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

    def test_views(self):
        self.assertEqual(self.one("select label, vmin, minutes, clvl_last, kills_last, deaths_last, died_events, no_bound, no_bound_collapsed "
                                  "from v_arm_summary"), [("Earned", 5.5, 5, 4, 20, 1, 1, 1, 4)])
        self.assertEqual(self.one("select count(*) from v_green_lever"), [(0,)])  # not a lever experiment
        sql = self.one("select sql from sqlite_master where name='v_green_lever'")[0][0]
        self.assertIn("PENDING OWNER CONFIRMATION", sql)
        self.assertIn("PENDING OWNER CONFIRMATION", self.one("select doc from view_doc where view='v_green_lever'")[0][0])

    def test_green_lever_still_gaining(self):
        c = sqlite3.connect(self.db)
        c.execute("update arm set experiment='exp-lever-x'")
        # last minute (age 300) is both the 500 and the 1000 mark: kills equal, not gaining
        self.assertEqual(c.execute("select still_gaining, green from v_green_lever").fetchall(), [(0, "no")])
        c.execute("update minute set age=700 where idx=5")  # now 500 -> kills 9, 1000 -> kills 20: gaining; kph 240 < 300 keeps green no
        self.assertEqual(c.execute("select kills500, kills1000, still_gaining, green from v_green_lever").fetchall(), [(9, 20, 1, "no")])
        c.close()

    def test_discover_and_warnings(self):
        os.makedirs(os.path.join(self.root, "scratch"))
        os.makedirs(os.path.join(self.root, "night-x", "a1", "out"))  # arm dir with no results.json
        os.makedirs(os.path.join(self.root, "night-x", "a2", "out"))
        open(os.path.join(self.root, "night-x", "a2", "out", "results.json"), "w").write("{broken")
        bad = os.path.join(self.root, "night-x", "a3", "out")
        os.makedirs(bad)
        json.dump({"results": [{"id": "r", "seed": 1}]}, open(os.path.join(bad, "results.json"), "w"))
        os.mkdir(os.path.join(bad, "x.bot.log"))  # a log that cannot be opened as a file
        self.assertEqual(armsdb.discover_exps(self.root), ["exp-t", "night-x"])
        db = os.path.join(self.root, "all.sqlite")
        armsdb.build(self.root, db, None)
        c = sqlite3.connect(db)
        self.assertEqual(c.execute("select count(*) from arm").fetchone(), (1,))  # the bad-log arm was rolled back whole
        self.assertEqual(sorted(w[0] for w in c.execute("select what from build_warnings")),
                         ["arm skipped", "no results.json", "unreadable results.json"])
        self.assertEqual(c.execute("select experiment, arms, warnings from experiment_built order by 1").fetchall(),
                         [("exp-t", 1, 0), ("night-x", 0, 3)])
        c.close()
        # the corpus is untouched and the only write was the sqlite file (plus its .tmp, renamed away)
        self.assertFalse(os.path.exists(db + ".tmp"))

    def test_since_incremental(self):
        db = os.path.join(self.root, "inc.sqlite")
        armsdb.build(self.root, db, None)
        os.makedirs(os.path.join(self.root, "exp-u", "a", "out"))
        json.dump({"results": [{"id": "r", "seed": 2, "status": "GREEN"}]}, open(os.path.join(self.root, "exp-u", "a", "out", "results.json"), "w"))
        old = 1_000_000_000
        os.utime(os.path.join(self.root, "exp-t"), (old, old))
        armsdb.build(self.root, db, None, since="2020-01-01")
        self.assertEqual(armsdb.build.added, ["exp-u"])  # exp-t is old and present: untouched
        c = sqlite3.connect(db)
        self.assertEqual(c.execute("select experiment from arm order by 1").fetchall(), [("exp-t",), ("exp-u",)])
        self.assertEqual(c.execute("select count(*) from minute where arm_id like 'exp-t/%'").fetchone()[0], 5)
        c.close()
        # a newer experiment is replaced, not duplicated
        os.utime(os.path.join(self.root, "exp-t"), None)
        armsdb.build(self.root, db, None, since="2020-01-01")
        self.assertIn("exp-t", armsdb.build.added)
        c = sqlite3.connect(db)
        self.assertEqual(c.execute("select count(*) from arm").fetchone(), (2,))
        self.assertEqual(c.execute("select count(*) from minute").fetchone()[0], 5)
        c.close()

    def test_release_line_in_seed_ledger_skipped(self):
        open(os.path.join(self.root, "seed-ledger.jsonl"), "a").write(json.dumps({"released": True, "experiment": "t", "seeds": [7]}) + "\n")
        armsdb.build(self.root, self.db, ["exp-t"])
        self.assertEqual(sqlite3.connect(self.db).execute("select count(*) from seed_ledger").fetchone(), (1,))

    def test_refresh_script_never_fails(self):
        import subprocess
        sh = os.path.join(os.path.dirname(os.path.abspath(__file__)), "armsdb_refresh.sh")
        self.assertTrue(os.access(sh, os.X_OK))
        env = dict(os.environ, HOME=self.root)  # empty corpus under HOME/.cache/andyrecert: build still must not fail the caller
        self.assertEqual(subprocess.run([sh], env=env).returncode, 0)


if __name__ == "__main__":
    unittest.main()
