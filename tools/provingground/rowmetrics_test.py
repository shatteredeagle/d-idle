#!/usr/bin/env python3
"""Offline test of rowmetrics.py --panel on short synthetic bot logs (no real logs, no game).

Expected numbers are worked out by hand from the log below, with the same cut the lane-lab scripts use: an event belongs to
the window of the last `minute` line before it; window = minute age 301..600, cumulative = age 1..300."""
import atexit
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


def fixture_lines():
    """x.bot.log of the 660-minute Amazon arm ARMT, built here because *.log is gitignored. Ages 100, 300 and 600 are old-format
    minute lines (no weapon, ammo or refusal fields); the line at 660 has the new format (cards tslogminute, tsweapon)."""
    def m(age, clvl, kills, deaths, lost, gold, **kw):
        o = minute(age, clvl, kills, deaths, lost, gold)
        o.update(kw)
        return o
    L = [attack("Attack")] * 3 + [attack("Fire Arrow")] * 2 + [attack("Multiple Shot")]
    L.append(m(100, 5, 300, 0, 60, 300, table="sololeveling_amazon_start"))
    L.append({"msg": "split", "id": "den", "dmin": 17, "clvl": 4, "deaths": 0})
    L += [{"msg": "step refused", "why": "bank"}] * 2 + [{"msg": "step refused", "why": "not ready: clvl (3 < 5)"},
                                                       {"msg": "portal cast refused", "why": "x"}, {"msg": "combat escape blocked"}, {"msg": "portal cast refused"}]
    L += [{"msg": "shop: bought", "item": "Minor Healing Potion"}] * 2 + [{"msg": "shop: bought", "item": "Minor Mana Potion"}] * 2
    L.append({"msg": "shop: bought", "item": "Scroll of Town Portal"})
    L += [{"msg": "town entry"}] * 2 + [{"msg": "nav stuck"}, {"msg": "invariant stall-root"}]
    L += [{"msg": "killtime", "total": t} for t in (3.0, 4.0, 5.0)]
    L.append(m(300, 9, 600, 0, 150, 500))
    # death 1: no potion, 40 percent at 9 s, falling: flat low. death 2: a potion left.
    L.append({"msg": "character died", "area": "Den", "killer": "Misshapen", "lastDamage": 30, "beltHP": 0, "packHP": 0,
              "potionsDrunk": 0, "lifeTrail10s": "9:40,8:35,7:30,6:30,5:20,4:15,3:10,2:5,1:0"})
    L.append({"msg": "character died", "area": "Cave", "killer": "Zombie", "beltHP": 2, "packHP": 0, "lifeTrail10s": "9:90,5:50,1:0"})
    L += [{"msg": "boss decision", "bossLife": 60}, {"msg": "boss decision", "bossLife": 40},
          {"msg": "boss run", "boss": "Blood Raven", "killed": False, "phases": "outer-clear,attack,hazard:adds"},
          {"msg": "boss decision", "bossLife": 90},
          {"msg": "boss run", "boss": "Blood Raven", "killed": True, "phases": "outer-clear,attack,killed"}]
    L += [{"msg": "paused after too many deaths"}]
    L.append(m(400, 10, 800, 2, 200, 600))
    L += [{"msg": "combat weapon problem", "why": "launcher without quiver", "weapon": "sbw", "ammo": 0}]
    L.append(m(450, 11, 900, 2, 250, 650))
    L.append({"msg": "self pause ended by timeout"})
    L.append(m(600, 12, 1000, 2, 290, 700, table="sololeveling_amazon_start", potionsUsed=60, stashGold=5, restarts=2, dmgTaken=10, hitsTaken=3))
    L.append(m(660, 13, 1100, 2, 320, 760, table="sololeveling_amazon_start", potionsUsed=61, stashGold=5, restarts=2, weapon="launcher", ammo=0,
               refusedStep=3, refusedHold=1, refusedBy="hold:a:1,step:bank:2,step:clvl:1"))
    return L


def _make_fixture():
    root = tempfile.mkdtemp()
    atexit.register(shutil.rmtree, root, True)
    dst = os.path.join(root, "fixture")
    shutil.copytree(os.path.join(here, "signals", "fixture"), dst)
    write(os.path.join(dst, "ARMT", "row-1", "out", "x.bot.log"), fixture_lines())
    return dst


fixture = _make_fixture()


def sig_run(*args):
    o = subprocess.run([sys.executable, "-I", tool, *args], capture_output=True, text=True)
    return o.returncode, o.stdout, o.stderr


class Signals(unittest.TestCase):
    """SIGNALS.json on signals/fixture/ARMT (a 660-minute Amazon arm; every number below is counted by hand from x.bot.log)."""

    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d)
        rc, out, err = sig_run("--panel", "--json", fixture)
        self.assertEqual(rc, 0, err)
        rows = json.loads(out)
        self.assertEqual(len(rows), 1)
        self.s = rows[0]["signals"]

    def test_fixed_keys_and_identity(self):
        for read in ("min600", "end"):
            x = self.s[read]
            for k in ("pin", "engine", "row", "class", "seed", "cell", "knobs", "config_hash", "table", "label", "writes_after_start",
                      "pace", "deaths", "refusals", "supply", "stalls", "bow_ammo", "time_to_kill", "build", "boss_attempts",
                      "hit_source", "engine_health", "game_min", "life_lost_per_kill", "potions_bought_per_vh", "boss_decisions", "paused", "stalled"):
                self.assertIn(k, x)
            self.assertEqual(x["read"], read)
            self.assertEqual((x["pin"][:8], x["engine"], x["row"], x["class"], x["seed"], x["cell"]), ("01234567", "e882f88b", "level.x", "Amazon", 6685, "T1"))
            self.assertEqual((x["knobs"], x["config_hash"], x["label"], x["writes_after_start"], x["table"]),
                             (["bot.a=1", "bot.b=2"], "52deff71d2ad", "Earned", 0, "sololeveling_amazon_start"))

    def test_min600_read(self):
        x = self.s["min600"]
        self.assertEqual(x["game_min"], 600)
        self.assertEqual((x["pace"]["clvl_h5"], x["pace"]["clvl_h10"], x["pace"]["clvl_end"]), (9, 12, 12))
        self.assertEqual(x["pace"]["splits"], [{"id": "den", "dmin": 17, "clvl": 4, "deaths": 0}])
        d = x["deaths"]
        self.assertEqual((d["count"], d["flat_low_no_potion"]), (2, 1))     # only the first death: no potion and 40 percent life 9 s before
        self.assertAlmostEqual(d["per_1000_min"], 3.33, places=2)
        r = x["refusals"]
        self.assertEqual(r["total"], 6)
        self.assertEqual(r["by_reason"]["step: bank"], 2)
        self.assertEqual(r["by_reason"]["step: not ready: clvl"], 1)
        self.assertAlmostEqual(r["per_vh_by_reason"]["step: bank"], 0.2)
        s = x["supply"]
        self.assertEqual(s["bought"], {"hp": 2, "mp": 2, "scrolls": 1, "other": 0})
        self.assertAlmostEqual(s["potions_bought_per_vh"], 0.4)
        self.assertEqual((s["trips"], s["gold"], s["stash_gold"], s["potions_used"]), (2, 700, 5, 60))
        st = x["stalls"]
        self.assertEqual((st["stall_invariant_hits"], st["pauses"], st["paused_min"], st["nav_stuck"]), (1, 1, 150, 1))
        self.assertEqual((x["paused"], x["stalled"]), (True, True))
        self.assertEqual(x["time_to_kill"]["median_s"], 4.0)
        self.assertEqual(x["build"]["top_skills"], ["Attack", "Fire Arrow", "Multiple Shot"])
        b = x["boss_attempts"]
        self.assertEqual((b["runs"], b["decisions"], b["by_boss"]), (2, 3, {"Blood Raven": {"runs": 2, "killed": 1}}))
        self.assertEqual([(a["killed"], a["end"], a["lowest_boss_life_pct"]) for a in b["attempts"]], [(False, "hazard:adds", 40), (True, "killed", 90)])
        self.assertEqual(x["hit_source"]["by_killer"], {"Misshapen": 1, "Zombie": 1})
        self.assertEqual(x["engine_health"]["restarts"], 2)
        self.assertEqual(x["engine_health"]["ledger"]["pace"], 11.5)
        self.assertAlmostEqual(x["life_lost_per_kill"], 0.29, places=2)

    def test_bow_ammo_null_until_the_minute_line_has_it(self):
        self.assertEqual((self.s["min600"]["bow_ammo"]["weapon"], self.s["min600"]["bow_ammo"]["ammo"]), (None, None))
        self.assertEqual(self.s["min600"]["bow_ammo"]["problem_lines"], 1)
        self.assertEqual((self.s["end"]["bow_ammo"]["weapon"], self.s["end"]["bow_ammo"]["ammo"]), ("launcher", 0))
        self.assertTrue(self.s["end"]["bow_ammo"]["launcher_ammo_zero"])
        self.assertIsNone(self.s["min600"]["bow_ammo"]["launcher_ammo_zero"])

    def test_refusal_counters_of_the_minute_line(self):
        self.assertIsNone(self.s["min600"]["refusals"]["minute_counters"])      # old-format minute line: null, no crash
        c = self.s["end"]["refusals"]["minute_counters"]
        self.assertEqual((c["step"], c["hold"]), (3, 1))
        self.assertEqual(c["by_reason"], {"hold:a": 1, "step:bank": 2, "step:clvl": 1})
        self.assertAlmostEqual(c["per_vh_by_reason"]["step:bank"], 2 / 11.0, places=2)

    def test_deaths_per_boss_run_and_flat_low(self):
        d = self.s["min600"]["deaths"]
        self.assertEqual(d["per_boss_run"], 1.0)                                  # 2 deaths, 2 boss runs
        self.assertEqual([x["flat_low_no_potion"] for x in d["list"]], [True, False])
        self.assertFalse(self.s["min600"]["deaths"]["list"][0]["drank_in_trail"])

    def test_text_panel_prints_flat_low_and_refusals(self):
        rc, out, err = sig_run("--panel", fixture)
        self.assertEqual(rc, 0, err)
        self.assertIn("deaths=2 flat_low=1 deaths/boss_run=1.00", out)
        self.assertIn("step: bank=0.18/vh", out)
        self.assertIn("minute step:bank=0.18/vh", out)

    def test_end_read_adds_the_last_minute(self):
        e = self.s["end"]
        self.assertEqual((e["game_min"], e["pace"]["clvl_end"], e["supply"]["gold"]), (660, 13, 760))
        self.assertAlmostEqual(e["deaths"]["per_1000_min"], 3.03, places=2)

    def test_short_log_has_no_min600_and_no_identity(self):
        write(os.path.join(self.d, "r", "out", "x.bot.log"), [minute(50, 5, 20, 0, 40)])
        x = json.loads(sig_run("--panel", "--json", os.path.join(self.d, "r"))[1])[0]["signals"]
        self.assertIsNone(x["min600"])
        e = x["end"]
        self.assertEqual((e["game_min"], e["pin"], e["cell"], e["config_hash"], e["label"], e["knobs"]), (50, None, None, None, None, []))
        self.assertIsNone(e["pace"]["clvl_h5"])
        self.assertEqual((e["deaths"]["count"], e["refusals"]["total"], e["paused"], e["stalled"]), (0, 0, False, False))

    def test_write_signals_files(self):
        shutil.copytree(os.path.join(fixture, "ARMT"), os.path.join(self.d, "ARMT"))
        rc, _, err = sig_run("--panel", "--write-signals", os.path.join(self.d, "ARMT"))
        self.assertEqual(rc, 0, err)
        run = os.path.join(self.d, "ARMT", "row-1")
        a = json.load(open(os.path.join(run, "SIGNALS.min600.json")))
        b = json.load(open(os.path.join(run, "SIGNALS.json")))
        self.assertEqual((a["read"], b["read"], a["game_min"], b["game_min"]), ("min600", "end", 600, 660))
        self.assertEqual((b["pin"][:8], b["cell"], b["seed"]), ("01234567", "T1", 6685))

    def test_stopread_reads_the_min600_file(self):
        arm = os.path.join(self.d, "arm")
        os.makedirs(arm)
        with open(os.path.join(arm, "results.json"), "w") as f:
            json.dump(self.s["min600"], f)
        o = subprocess.run(["bash", os.path.join(here, "stopread.sh"), "read", arm], capture_output=True, text=True)
        self.assertEqual(o.returncode, 10, o.stdout + o.stderr)     # the fixture paused and stalled: STOP
        self.assertIn("paused, stalled", o.stdout)
        self.assertIn("boss_decisions=3", o.stdout)

    def test_night_table_control_beside_treatments(self):
        def arm(name, cell, cls, knobs, seed):
            dst = os.path.join(self.d, "night", name)
            shutil.copytree(os.path.join(fixture, "ARMT"), dst)
            s = open(os.path.join(dst, "ARM.txt")).read().replace("cell T1", "cell " + cell).replace("arm ARMT", "arm " + name)
            s = "\n".join(("knobs " + knobs) if ln.startswith("knobs ") else ln for ln in s.split("\n"))
            open(os.path.join(dst, "ARM.txt"), "w").write(s)
            r = os.path.join(dst, "row-1", "RUN.txt")
            open(r, "w").write(open(r).read().replace("class Amazon seed 6685", "class %s seed %d" % (cls, seed)))
            led = os.path.join(dst, "row-1", "out", "ledger.jsonl")
            o = json.loads(open(led).read())
            o["class"], o["seed"] = cls, seed
            open(led, "w").write(json.dumps(o) + "\n")
        arm("A_T2", "T2", "Amazon", "bot.a=1", 1)
        arm("A_CTL", "C0", "Amazon", "", 2)
        arm("B_T1", "BT", "Barbarian", "bot.b=2", 3)
        arm("B_CTL", "BC", "Barbarian", "", 4)
        night = os.path.join(self.d, "night")
        self.assertEqual(sig_run("--panel", "--write-signals", night)[0], 0)
        rc, out, err = sig_run("--night-table", night)
        self.assertEqual(rc, 0, err)
        head = out.splitlines()[0]
        self.assertLess(head.index("Amaz C0 (ctl)"), head.index("Amaz T2"))      # control first inside its class
        self.assertLess(head.index("Barb BC (ctl)"), head.index("Barb BT"))
        self.assertLess(head.index("Amaz T2"), head.index("Barb BC"))
        for s in ("deaths/1000min", "potions bought/vh", "stall hits", "writes after start", "Earned"):
            self.assertIn(s, out)
        self.assertEqual(out.count("(ctl)"), 2)
        rc, out2, _ = sig_run("--night-table", "--control", "T2", night)
        self.assertIn("Amaz T2 (ctl)", out2.splitlines()[0])
        self.assertEqual(sig_run("--night-table", os.path.join(self.d, "nowhere"))[0], 2)


STORED = os.path.expanduser("~/.cache/andyrecert/night-2026-12-24-AF/SXPR6395")


@unittest.skipUnless(os.path.isdir(STORED) and shutil.which("zstd"), "stored arm of night 2026-12-24 not on this host")
class StoredArm(unittest.TestCase):
    """The finished Paladin arm SXPR6395 (zst log): the signals equal a hand grep of its bot.log (cards panel2, econstall)."""

    def test_counts_match_grep(self):
        logs = [os.path.join(dp, f) for dp, _, fs in os.walk(STORED) for f in fs if f.endswith("bot.log.zst")]
        self.assertEqual(len(logs), 1)

        def grep(pat):
            z = subprocess.Popen(["nice", "-n", "19", "zstd", "-dc", logs[0]], stdout=subprocess.PIPE)
            o = subprocess.run(["grep", "-c", pat], stdin=z.stdout, capture_output=True, text=True)
            z.stdout.close()
            z.wait()
            return int(o.stdout.strip() or 0)
        e = json.loads(sig_run("--panel", "--json", STORED)[1])[0]["signals"]["end"]
        self.assertEqual(e["deaths"]["count"], grep('"msg":"character died"'))
        self.assertEqual(e["refusals"]["total"], grep('"msg":"step refused"') + grep('"msg":"portal cast refused') + grep('"msg":"combat escape blocked'))
        self.assertEqual(sum(e["supply"]["bought"].values()), grep('"msg":"shop: bought"'))
        self.assertEqual(e["supply"]["trips"], grep('"msg":"town entry"'))
        self.assertEqual(e["supply"]["drink_lines"], grep('"msg":"potion: drank"'))
        self.assertEqual(e["time_to_kill"]["n"], grep('"msg":"killtime"'))
        self.assertEqual(e["engine_health"]["nav_stuck"], grep('"msg":"nav stuck"'))
        self.assertEqual(e["bow_ammo"]["problem_lines"], grep('"msg":"combat weapon problem'))
        self.assertEqual((e["class"], e["seed"], e["writes_after_start"]), ("Paladin", 6395, 0))
        self.assertIn(e["label"], ("Earned", "Verified", "Unverified"))





def death(trail, belt=0, pack=0, drunk=None):
    o = {"msg": "character died", "area": "Den", "killer": "Zombie", "beltHP": belt, "packHP": pack, "lifeTrail10s": trail}
    if drunk is not None:
        o["potionsDrunk"] = drunk
    return o


class FlatLowLife(unittest.TestCase):
    """Death lines in the shape of the seed 6712 deaths: no potion left, and the trail either falls flat or shows a drink."""

    def flags(self, deaths, extra=()):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        write(os.path.join(d, "r", "out", "x.bot.log"), [minute(100, 8, 100, 0, 50), *extra, *deaths, minute(110, 8, 110, len(deaths), 60)])
        e = json.loads(sig_run("--panel", "--json", os.path.join(d, "r"))[1])[0]["signals"]["end"]["deaths"]
        return [x["flat_low_no_potion"] for x in e["list"]], e

    def test_flat_trail_without_potions_is_flagged(self):
        flags, e = self.flags([death("9:30,8:28,7:25,6:20,5:15,4:10,3:8,2:4,1:0", drunk=0)])
        self.assertEqual((flags, e["flat_low_no_potion"]), ([True], 1))

    def test_a_drink_in_the_trail_is_not_flat(self):
        self.assertEqual(self.flags([death("9:30,8:28,7:30,6:75,5:70,4:40,3:20,2:10,1:0")])[0], [False])
        self.assertEqual(self.flags([death("9:30,8:25,1:0", drunk=1)])[0], [False])

    def test_potion_left_or_high_life_or_no_trail_is_not_flagged(self):
        flags, _ = self.flags([death("9:30,1:0", belt=1), death("9:30,1:0", pack=2), death("9:90,1:0"), death(None)])
        self.assertEqual(flags, [False] * 4)

    def test_no_boss_run_means_null_rate(self):
        _, e = self.flags([death("9:30,1:0")])
        self.assertIsNone(e["per_boss_run"])


class OldFormatLogs(unittest.TestCase):
    def test_minute_lines_without_the_new_fields_give_null(self):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        write(os.path.join(d, "r", "out", "x.bot.log"), [minute(100, 8, 100, 0, 50), minute(200, 9, 150, 0, 60)])
        e = json.loads(sig_run("--panel", "--json", os.path.join(d, "r"))[1])[0]["signals"]["end"]
        self.assertEqual((e["bow_ammo"]["weapon"], e["bow_ammo"]["ammo"], e["bow_ammo"]["launcher_ammo_zero"]), (None, None, None))
        self.assertIsNone(e["refusals"]["minute_counters"])
        rc, out, _ = sig_run("--panel", os.path.join(d, "r"))
        self.assertEqual(rc, 0)
        self.assertIn("refusals total=0 step=- hold=-  none", out)

    def test_unknown_and_na_ammo_stay_strings(self):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        m = minute(100, 8, 100, 0, 50)
        m.update(weapon="melee", ammo="n/a", refusedStep=0, refusedHold=0)
        write(os.path.join(d, "r", "out", "x.bot.log"), [m])
        e = json.loads(sig_run("--panel", "--json", os.path.join(d, "r"))[1])[0]["signals"]["end"]
        self.assertEqual((e["bow_ammo"]["weapon"], e["bow_ammo"]["ammo"], e["bow_ammo"]["launcher_ammo_zero"]), ("melee", "n/a", False))
        self.assertEqual(e["refusals"]["minute_counters"]["by_reason"], {})


class AttemptsTest(unittest.TestCase):
    """Hand-built night: Paladin arm (3 runs, 1 kill), two Barbarian arms in one cell (4 runs, 0 kills; one retreat, one void)."""

    def arm(self, root, name, cls, cell, pin, knobs, runs, ledger=True):
        d = os.path.join(root, name)
        os.makedirs(os.path.join(d, "row-1", "out"))
        with open(os.path.join(d, "ARM.txt"), "w") as f:
            f.write("arm %s\ncell %s\nrow row-1\npin %s\nknobs %s\n" % (name, cell, pin, knobs))
        with open(os.path.join(d, "row-1", "RUN.txt"), "w") as f:
            f.write("row row-1 class %s seed 1\n" % cls)
        if ledger:
            with open(os.path.join(d, "row-1", "out", "ledger.jsonl"), "w") as f:
                f.write(json.dumps({"class": cls}) + "\n")
        write(os.path.join(d, "row-1", "out", "x.bot.log"),
              [dict({"msg": "boss run", "boss": "Andariel"}, **r) for r in runs] + [{"msg": "boss run", "boss": "The Smith", "killed": True}])

    def test_pooled_table_and_read_marks(self):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        night = os.path.join(d, "night-x")
        retreat = {"killed": False, "class": "behaviour", "cause": "misfire", "detail": "retreat"}
        self.arm(night, "P1", "Paladin", "A", "aaaaaaaaaaaaaa", "k=1", [{"killed": True}, retreat, {"killed": False, "class": "void"}])
        self.arm(night, "B1", "Barbarian", "B", "bbbbbbbbbbbbbb", "", [retreat, {"killed": False}], ledger=False)
        self.arm(night, "B2", "Barbarian", "B", "bbbbbbbbbbbbbb", "", [retreat, {"killed": False, "class": "void"}])
        rc, out, _ = sig_run("--attempts", night)
        self.assertEqual(rc, 0)
        self.assertIn("3 arms, 7 runs", out)
        self.assertRegex(out, r"Paladin\s+1\s+3\s+1\s+3\s+1\s+1")
        self.assertRegex(out, r"Barbarian\s+2\s+4\s+0\s+-\s+2\s+1")   # the ledger-less arm still gets its class from RUN.txt
        self.assertRegex(out, r"Paladin\s+1\s+3\s+1\s+33.33%.*read")      # 1 arm: a read
        self.assertRegex(out, r"k=1\s+1\s+3\s+1")
        self.assertRegex(out, r"-\s+2\s+4\s+0\s+0.00%\s+0.0% to 49.0%")   # arms with no knob pool under '-'
        rows = json.loads(sig_run("--attempts", "--json", night)[1])
        self.assertEqual(sorted((r["arm"], r["runs"], r["kills"]) for r in rows), [("B1", 2, 0), ("B2", 2, 0), ("P1", 3, 1)])

    def test_wilson(self):
        sys.path.insert(0, here)
        import rowmetrics
        lo, hi = rowmetrics.wilson(0, 4)
        self.assertEqual(lo, 0.0)
        self.assertAlmostEqual(hi, 0.4899, places=3)
        self.assertEqual(rowmetrics.wilson(0, 0), (None, None))
        lo, hi = rowmetrics.wilson(5, 10)
        self.assertAlmostEqual(lo + hi, 1.0, places=6)


if __name__ == "__main__":
    unittest.main()
