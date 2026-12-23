#!/usr/bin/env python3
"""Offline test of rowmetrics.py --panel on short synthetic bot logs (no real logs, no game).

Expected numbers are worked out by hand from the log below, with the same cut the lane-lab scripts use: an event belongs to
the window of the last `minute` line before it; window = minute age 301..600, cumulative = age 1..300."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

here = os.path.dirname(os.path.abspath(__file__))
tool = os.path.join(here, "rowmetrics.py")


def minute(age, clvl, kills, deaths, lost, gold=100, life=200, maxlife=250):
    return {"msg": "minute", "age": age, "clvl": clvl, "kills": kills, "deaths": deaths, "lifeLost": lost, "gold": gold,
            "life": life, "maxLife": maxlife}


def attack(skill):
    return {"msg": "journal", "ev": "engage", "code": "attack", "skill": skill}


def drank(kind, life, rule, source):
    return {"msg": "potion: drank", "kind": kind, "life_pct": life, "mana_pct": 50, "rule": rule, "source": source, "from": "belt"}


def log_lines():
    L = []
    L += [attack("Fire Bolt")] * 5 + [attack("Fire Ball")] * 3 + [attack("Attack")] * 2 + [attack("Static Field")]
    L.append(minute(100, 8, 100, 0, 50))
    L.append(drank("hp", 72, "life-line", "runner"))
    L.append({"msg": "shop: bought", "item": "Minor Healing Potion", "price": 30})
    L.append({"msg": "shop: bought", "item": "Minor Mana Potion", "price": 30})
    L.append({"msg": "shop: bought", "item": "Tome of Town Portal", "price": 450})   # a tome is not a scroll
    L.append({"msg": "death autopsy: fighting in Cave Level 1, killed by X", "area": "Cave Level 1", "killer": "X"})
    L.append(minute(300, 10, 400, 1, 150))                                           # last row of the cumulative part
    L.append({"msg": "shop: bought", "item": "Scroll of Town Portal", "price": 100})  # still cumulative (last minute age 300)
    L.append(minute(301, 10, 405, 1, 10))
    L.append({"msg": "shop: bought", "item": "Light Healing Potion", "price": 50})
    L.append({"msg": "shop: bought", "item": "Light Healing Potion", "price": 50})
    L.append(drank("hp", 74, "life-line", "runner"))
    L.append(drank("hp", 71, "life-line", "runner"))
    L.append(drank("hp", 33, "crowd", "crowd"))
    L.append(drank("mp", 20, "mana-line", "runner"))
    L.append({"msg": "shop: bought", "item": "Light Mana Potion", "price": 50})
    for _ in range(10):
        L.append({"msg": "shop: bought", "item": "Scroll of Town Portal", "price": 100})
    L.append({"msg": "nav stalled by monsters, yielding", "near": 1})
    L.append({"msg": "portal cast refused: expected damage 9 reaches 1"})
    L.append({"msg": "kitgate-trip", "level": "INFO", "missing": "mana"})
    L.append({"msg": "death autopsy: x", "area": "Stony Field", "killer": "Y"})
    L.append({"msg": "death autopsy: x", "area": "Stony Field", "killer": "Y"})
    L.append(minute(450, 12, 800, 3, 100))
    L.append({"msg": "boss decision", "boss": "Andariel", "kind": "retreat", "bossLife": 80})
    L.append({"msg": "boss decision", "boss": "Andariel", "kind": "retreat", "bossLife": 35})
    L.append({"msg": "boss run", "boss": "Andariel", "killed": False})
    L.append(minute(600, 13, 1000, 3, 90))
    L.append({"msg": "kitgate-trip"})
    L.append({"msg": "paused after too many deaths", "lastHour": 8})
    L.append({"msg": "shop: bought", "item": "Minor Healing Potion", "price": 30})   # last row age 600: window
    L.append(minute(601, 13, 1010, 3, 999))                                          # beyond the window, counted nowhere
    L.append({"msg": "invariant mode-no-exit", "detail": "x"})
    L.append({"msg": "kitgate-trip"})
    L.append({"msg": "paused after too many deaths"})
    return L


def write(path, lines, zst=False):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    data = "\n".join(json.dumps(x, separators=(",", ":")) for x in lines) + "\n"
    if zst:
        subprocess.run(["zstd", "-q", "-o", path], input=data.encode(), check=True)
    else:
        with open(path, "w") as f:
            f.write(data)


def run(*args):
    o = subprocess.run([sys.executable, "-I", tool, "--panel", *args], capture_output=True, text=True)
    return o.returncode, o.stdout, o.stderr


class Panel(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d)

    def row(self, name="ARM1", zst=False):
        night = os.path.join(self.d, "night")
        write(os.path.join(night, name, "level.x-1", "out", "level.x_S_1.bot.log" + (".zst" if zst else "")), log_lines(), zst)
        rc, out, err = run(night, "--json")
        self.assertEqual(rc, 0, err)
        rows = json.loads(out)
        self.assertEqual(len(rows), 1)
        return rows[0]

    def test_window_numbers(self):
        r = self.row()
        w, c = r["win"], r["cum"]
        # kills 400 -> 1000 over age 301..600: row 301 adds 5, 450 adds 395, 600 adds 200 = 600; lifeLost 10+100+90 = 200
        self.assertEqual(w["kills"], 600)
        self.assertAlmostEqual(w["life_lost_per_kill"], 0.33, places=2)
        self.assertEqual(w["minutes"], 300)
        self.assertAlmostEqual(w["healing_per_vh"], 0.6, places=2)    # 2 Light + 1 Minor after the row at 600
        self.assertAlmostEqual(w["mana_per_vh"], 0.2, places=2)
        self.assertAlmostEqual(w["scrolls_per_vh"], 2.0, places=2)    # 10 scrolls, none of them the tome
        self.assertEqual(w["deaths"], 2)
        self.assertEqual(w["deaths_by_area"], {"Stony Field": 2})
        self.assertEqual((w["clvl"], w["gold"]), (13, 100))
        self.assertEqual((w["yields"], w["portal_refused"]), (1, 1))
        self.assertAlmostEqual(w["portal_refused_per_vh"], 0.2, places=2)
        # cumulative: kills 400 (first row counts from 0), lifeLost 200, one scroll after the row at 300
        self.assertEqual(c["kills"], 400)
        self.assertAlmostEqual(c["life_lost_per_kill"], 0.5, places=2)
        self.assertAlmostEqual(c["healing_per_vh"], 0.2, places=2)
        self.assertAlmostEqual(c["mana_per_vh"], 0.2, places=2)
        self.assertAlmostEqual(c["scrolls_per_vh"], 0.2, places=2)
        self.assertEqual((c["deaths"], c["clvl"]), (1, 10))
        self.assertEqual(c["deaths_by_area"], {"Cave Level 1": 1})

    def test_build_pause_andariel_kitgate(self):
        r = self.row()
        self.assertEqual(r["build"], ["Fire Bolt", "Fire Ball", "Attack"])
        self.assertEqual(r["build_counts"]["Fire Bolt"], 5)
        self.assertEqual(r["pauses"], [{"age": 600, "deaths": 3, "after_600": False}, {"age": 601, "deaths": 3, "after_600": True}])
        a = r["andariel_first"]
        self.assertEqual((a["age"], a["clvl"], a["maxLife"], a["gold"], a["killed"], a["lowest_boss_life_pct"]), (450, 12, 250, 100, False, 35))
        self.assertEqual(r["kitgate"]["trips"], 3)
        self.assertAlmostEqual(r["kitgate"]["per_game_min"], 3 / 601, places=4)
        self.assertEqual(r["gates"]["stallroot_zero_mode_no_exit"], False)
        self.assertEqual(r["gates"]["threatobs_refused_per_vh_lt_2"], True)
        self.assertIsNone(r["gates"]["leavefall_repeat_verdicts_down_80pct"])

    def test_drinks_binned_by_life(self):
        r = self.row()
        w, c = r["win"], r["cum"]
        self.assertEqual(w["drinks"]["hp"], {"n": 3, "per_vh": 0.6, "by_life_pct_bin": {"30": 1, "70": 2}})
        self.assertEqual(w["drinks"]["mp"]["by_life_pct_bin"], {"20": 1})
        self.assertEqual(w["drinks_by_rule"], {"hp/crowd/crowd": 1, "hp/life-line/runner": 2, "mp/mana-line/runner": 1})
        self.assertEqual(c["drinks"]["hp"], {"n": 1, "per_vh": 0.2, "by_life_pct_bin": {"70": 1}})
        self.assertEqual(r["first_hp_drink_life_pct"], 72)
        rc, out, err = run(os.path.join(self.d, "night"))
        self.assertEqual(rc, 0, err)
        self.assertIn("70:2", out)

    def test_two_builds_have_own_rows(self):
        # a Sorceress arm drinking at the 75 line and a Paladin arm that never drinks: separate rows, no bleed
        night = os.path.join(self.d, "night")
        write(os.path.join(night, "SORC", "level.x-1", "out", "a.bot.log"), log_lines())
        write(os.path.join(night, "PAL", "level.x-1", "out", "a.bot.log"), [minute(100, 8, 100, 0, 50), minute(301, 10, 400, 0, 5)])
        rc, out, err = run(night, "--json")
        self.assertEqual(rc, 0, err)
        rows = {r["arm"].split("/")[1]: r for r in json.loads(out)}
        self.assertEqual(rows["SORC"]["first_hp_drink_life_pct"], 72)
        self.assertEqual(rows["PAL"]["win"]["drinks"], {})
        self.assertIsNone(rows["PAL"]["first_hp_drink_life_pct"])

    @unittest.skipUnless(shutil.which("zstd"), "no zstd")
    def test_zst_same_as_plain(self):
        a = self.row("PLAIN")
        shutil.rmtree(os.path.join(self.d, "night"))
        b = self.row("PLAIN", zst=True)
        self.assertEqual(a, b)

    def test_paused_min_two_arms(self):
        def arm(name, extra):
            write(os.path.join(self.d, "n", name, "level.x-1", "out", "level.x_S_1.bot.log"), extra)
        mins = lambda a: {"msg": "minute", "age": a, "clvl": 13, "kills": 1, "deaths": 1, "gold": 0, "xp": 1}
        arm("A_resumed", [mins(450), {"msg": "paused after too many deaths"}, mins(451), mins(480),
                          {"msg": "self pause ended by timeout; trying again"}, mins(481), mins(500)])
        arm("B_to_end", [mins(450), {"msg": "paused after too many deaths"}, mins(451), mins(700)])
        arm("C_none", [mins(450), mins(500)])
        rc, out, err = run(os.path.join(self.d, "n"), "--json")
        self.assertEqual(rc, 0, err)
        r = {x["arm"].split("/")[1]: x for x in json.loads(out)}
        self.assertEqual({k: r[k]["paused_min"] for k in r}, {"A_resumed": 30, "B_to_end": 250, "C_none": 0})
        rc, out, _ = run(os.path.join(self.d, "n"))
        self.assertRegex(out, r"A_resumed/level.x-1\s+pauses=1 paused_min=30")
        self.assertEqual(out.count("pauses="), 2)

    def test_table_and_no_log(self):
        write(os.path.join(self.d, "r", "out", "x.bot.log"), log_lines())
        rc, out, _ = run(os.path.join(self.d, "r"))
        self.assertEqual(rc, 0)
        for s in ("window: game age 300..600", "cumulative", "Fire Bolt, Fire Ball, Attack", "0.33", "Stony Field 2"):
            self.assertIn(s, out)
        self.assertEqual(run(os.path.join(self.d, "empty-nowhere"))[0], 2)

    def test_short_run_has_no_window(self):
        write(os.path.join(self.d, "r", "out", "x.bot.log"), [minute(50, 5, 20, 0, 40)])
        r = json.loads(run(os.path.join(self.d, "r"), "--json")[1])[0]
        self.assertEqual(r["win"]["minutes"], 0)
        self.assertIsNone(r["win"]["life_lost_per_kill"])
        self.assertIsNone(r["win"]["healing_per_vh"])
        self.assertIsNone(r["andariel_first"])


def necro_lines():
    """Necromancer-like arm: 22 boss runs (21 Blood Raven incl. 1 kill, 1 Andariel), 3 with stage-retreat. Shapes copied from a real night."""
    L = [minute(100, 8, 100, 0, 50)]
    for i in range(22):
        boss = "Andariel" if i == 21 else "Blood Raven"
        ph = "stage,outer-clear,stage-retreat" if i < 3 else "outer-clear,locate,attack,hazard:adds"
        L.append({"time": "2026-12-22T09:54:51-05:00", "level": "INFO", "msg": "boss run", "inst": "pg-x", "boss": boss, "killed": i == 5,
                  "loot": 0, "phases": ph, "notes": "", "elapsed": "24s", "err": None})
    L.append({"msg": "combat kill", "inst": "pg-x", "monster": "Blood Raven", "class": 156, "boss": True, "xp": 796})
    L.append({"msg": "combat kill", "inst": "pg-x", "monster": "Fallen", "class": 1, "boss": False, "xp": 5})
    L.append({"msg": "killtime", "inst": "pg-x", "monster": "Blood Raven", "total": 59.1})
    return L


class BossRuns(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d)

    def rows(self):
        write(os.path.join(self.d, "n", "SORC", "out", "a.bot.log"), log_lines())
        write(os.path.join(self.d, "n", "NECRO", "out", "a.bot.log"), necro_lines())
        # text form of the observer lines, as results.json asserts them
        with open(os.path.join(self.d, "n", "NECRO", "out", "a.bot.log"), "a") as f:
            f.write("level=INFO msg=\"combat kill\" boss=true class=156 inst=pg-x last_skill=Bone Spear monster=Andariel path=board xp=796\n")
            f.write("combat kill boss=true class=156 inst=pg-x last_skill=Bone Spear monster=Andariel path=board since_cast_ms=480 xp=796\n")
        rc, out, err = run(os.path.join(self.d, "n"), "--json")
        self.assertEqual(rc, 0, err)
        return {r["arm"].split("/")[1]: r for r in json.loads(out)}, out

    def test_counts(self):
        rows, _ = self.rows()
        n = rows["NECRO"]
        self.assertEqual(n["boss_runs"], {"Andariel": 1, "Blood Raven": 21})
        self.assertEqual(n["boss_runs_killed"], {"Andariel": 0, "Blood Raven": 1})
        self.assertEqual(n["boss_stage_retreats"], {"Andariel": 0, "Blood Raven": 3})
        self.assertEqual(sum(n["boss_runs"].values()), 22)
        self.assertEqual(n["boss_observer_kills"], {"Andariel": 2, "Blood Raven": 1})
        self.assertEqual(n["boss_killtime_lines"]["Blood Raven"], 1)
        self.assertEqual(n["boss_kill_mismatch"], ["Andariel"])      # observer saw 2 kills, the runs say 0

    def test_zero_run_arm_and_table(self):
        rows, _ = self.rows()
        s = rows["SORC"]    # log_lines holds one Andariel run, not killed: a real zero-kill row
        self.assertEqual((s["boss_runs"], s["boss_runs_killed"]), ({"Andariel": 1}, {"Andariel": 0}))
        write(os.path.join(self.d, "z", "out", "a.bot.log"), [minute(50, 5, 20, 0, 40)])
        r = json.loads(run(os.path.join(self.d, "z"), "--json")[1])[0]
        self.assertEqual((r["boss_runs"], r["boss_kill_mismatch"]), ({}, []))
        out = run(os.path.join(self.d, "n"))[1]
        self.assertIn("Blood Raven 21/1/3 obs=1", out)
        self.assertIn("Andariel 1/0/0 obs=2 MISMATCH", out)


if __name__ == "__main__":
    unittest.main()
