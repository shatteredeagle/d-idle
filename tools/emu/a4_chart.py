#!/usr/bin/env python3
"""act4fid: writes docs/research/data/act4-fidelity-chart.json (the Act 4 Normal chart, same cell schema as act1-fidelity-chart.json).
Run from the repo root: python3 -I tools/emu/a4_chart.py. Edit this file, then rerun it and tools/research/build_fidelity_chart.py.
Unit counts per class come from docs/research/data/act4-pop-summary.txt (a4_pop.py output of the game.exe room fill)."""
import json
import os
import re

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")
DATA = os.path.join(ROOT, "docs", "research", "data")


def units():
    tot, pooled, mode = {}, {}, None
    for line in open(os.path.join(DATA, "act4-pop-summary.txt")):
        if line.startswith("pooled"):
            mode = "pooled"
        elif line.startswith("units over"):
            mode = "units"
        elif mode and re.match(r"\s+\w+\s+[\d.]+( %)?$", line):
            name, val = line.split()[:2]
            (pooled if mode == "pooled" else tot)[name] = float(val)
    return tot, pooled


UNITS, POOLED = units()
POOL_TOTAL = sum(POOLED.values())


def c(value, tag, count, note, partial=False):
    out = {"value": value, "tag": tag, "count": count, "note": note}
    if partial:
        out["partial"] = True
    return out


MR = {  # cases per hcIdx in the final mode-rate run (a4_rates.sh, seed 20261210)
    14: 1074, 72: 1028, 82: 1077, 120: 1077, 140: 1057, 153: 1083, 184: 1161, 189: 1117, 194: 1093, 243: 1070, 256: 1028, 298: 1071,
    299: 1080, 300: 1074, 301: 1041, 302: 1064, 303: 1069, 304: 1109, 305: 1102, 306: 1128, 307: 1043, 308: 1058, 309: 1142, 310: 1050,
    311: 1119, 312: 1094, 360: 1101, 361: 1022, 362: 1103, 403: 1080, 404: 1104, 409: 1068}


def fam(fid, name, ids, rows, classes, a1, regen, vel, think, missiles, special, uniques, verdict, part="levels", extra=None):
    n = int(sum(UNITS.get(k, 0) for k in classes)) or None
    w = None
    if part == "levels":
        w = round(sum(POOLED.get(k, 0) for k in classes) / POOL_TOTAL, 4)
    mr = sum(MR.get(r, 0) for r in rows)
    layers = {
        "stats": c("MATCH", "V run", n, "real Normal units of this family from game.exe's room fill: level, life range, exp, defence, six resists 0 differ vs the fork head rows (a4_stats.sh); all 734 rows 242,220 cases 0 differ (S monster-stats-trace R1)"),
        "think": think,
        "wake": c("MATCH", "S", None, "aidist blank for every row (D, 0 of 735), so 35 subtiles; aidel 15 in Normal (D); stand 85,820 and aidel 55,268 cases 0 differ (S mon-wake-trace, class-wide)"),
        "melee_roll": c("MATCH", "S", 100000, "A1 %s in Normal (D); physical roll, to-hit and get-hit 100,000 / 100,000 / 100,672 cases 0 differ (S monster-attack-trace, class-wide)" % a1),
        "cadence": c("UNTESTED", "V run", mr, "mode rate in every mode %d cases on this family's rows 0 differ (a4_rates.sh, FUN_00623f50 vs rules::monster_mode_rate); get-hit length 110,836 cases 0 differ (S, class-independent); action frame D; the fight loop U (L7, L10)" % mr, True),
        "missiles_flight": missiles,
        "status_effects": c("MATCH", "S", None, "freeze, chill, Static Field equal (S matrix MA11); poison and stun not re-run; curse put rule differs (S, matrix MA11)", True),
        "regeneration": c("MATCH", "V read", None, "DamageRegen %s (D); stat 0x4a set at spawn, per-frame loss in the head's fight/strike.cpp:1031 (V read, same as the Act 1 audit)" % regen),
        "velocity": c("MATCH", "S", 122646, "Velocity / Run %s (D); 122,646 cases x 2 seeds 0 mismatches (S fid-monster-move, class-wide); the think's paces are in the think replay (V run)" % vel),
        "special": special,
        "uniques_champions": c("UNTESTED", "S", None, uniques, True),
    }
    f = {"id": fid, "name": name, "monster_ids": ids, "part": part, "weight": w, "weight_tag": "V run" if w is not None else "U",
         "weight_group": "act4-levels" if part == "levels" else "act4-bosses", "verdict": verdict, "layers": layers}
    if n is not None:
        f["units_sampled"] = n
    if extra:
        f.update(extra)
    return f


def think_ok(n, text):
    return c("MATCH", "V run", n, text)


UMODS = "mod inits equal after pr-mods (157,618 cases, S matrix MA06); runtime effects of the rolled mods (explosion, spark, teleport, volley) not compared; champion and unique packs of this class appear in the room fill (flagged units, V run)"
NOMISS = c("NA", "D", None, "no MissA or missile skill on the row (D)")
FAMS = []
A = FAMS.append

A(fam("A4F1", "Razor Pit Demon (sandleaper5)", ["sandleaper5"], [82], ["sandleaper5"], "59-118", "2", "8 / 8",
      think_ok(3000, "SandLeaper think 3,000 cases 0 differ (V run, seed 20261206; also S covmonai2 1,500 on the older d2d)"),
      c("NA", "D", None, "Leap's missile leapknockback has no damage columns (D, range 2): the leap is the attack, see special"),
      c("UNTESTED", "V read", None, "Leap (Skill1 level 5, do-func 77, d2d kLeap): spot test FUN_005d9d50 and landing wait FUN_005da120 (S upstream leap_land_wait.py), knockback and the 15-frame think after a leap V read only; outcome never differenced"),
      UMODS, "UNTESTED"))
A(fam("A4F2", "Vile Mother line (vilemother1-3) with her Vile Dog young (vilechild1-3)", ["vilemother1", "vilemother2", "vilemother3", "vilechild1", "vilechild2", "vilechild3"], [298, 299, 300, 301, 302, 303],
      ["vilemother1", "vilemother2", "vilemother3"], "82-182 (young 44-76)", "2", "7 / 7 (young 8-10 / 10-12)",
      think_ok(6000, "VileMother 3,000 and VileDog 3,000 cases 0 differ (V run, seeds 20261206, 20261207); the think's inputs (young within 25, the lay spot FUN_005f9e30) are fed by d2d's game/ai/act4.cpp, not by the replay"),
      c("NA", "D", None, "no missile: the mother lays young (Nest), the young bite"),
      c("UNTESTED", "V read", None, "Nest (Skill1, do-func 91, d2d kNest FUN_005cbe00): the lay spot search FUN_005f9e30 (eight tries, FUN_005fd350), the young's class and count, d2d feeds them from game/ai/act4.cpp:2-8; Nest is never usable through the generic gate (FUN_005fd470 id 0xa7); outcome never run"),
      UMODS + "; Taintbreeder (vilemother2) is a superunique, see the bosses part", "UNTESTED"))
A(fam("A4F3", "Finger Mage line: Groper, Strangler, Storm Caster (fingermage1-3)", ["fingermage1", "fingermage2", "fingermage3"], [304, 305, 306],
      ["fingermage1", "fingermage2", "fingermage3"], "51-119", "2", "10 / 16",
      think_ok(3000, "FingerMage think 3,000 cases 0 differ (V run); the target's curse state test (FUN_006256b0) is fed by d2d's game/ai/act4.cpp:50"),
      c("UNTESTED", "D", None, "Skill1 FingerMageSpider (do-func 101, d2d kFingerMageSpider FUN_005ccfa0): missile fingermagespider physical 3-9 (HitShift 7) plus fire EMin 6 with a level bracket (D; Vel 6, Range 80, a sub-missile of itself); damage record and flight never run"),
      c("UNTESTED", "V read", None, "the spider cast puts the target's auratargetstate fingermagecurse on a hit (the head names state 0x54 for it, game/ai/act4.cpp:8); what the state does to the hero is not read in either engine here"),
      UMODS + "; the Grand Vizier of Chaos is a fingermage3 superunique (bosses part)", "UNTESTED"))
A(fam("A4F4", "Regurgitator line: Corpulent, Corpse Spitter, Maw Fiend (regurgitator1-3)", ["regurgitator1", "regurgitator2", "regurgitator3"], [307, 308, 309],
      ["regurgitator1", "regurgitator2", "regurgitator3"], "82-148", "2", "6-8 / 12",
      think_ok(3000, "Regurgitator think 3,000 cases 0 differ (V run); its corpse search within aip6 (a dead monster, not raised) is fed by d2d's game/ai/act4.cpp, not by the replay"),
      c("UNTESTED", "S", None, "MissA2 regurgitatorcorpse: record run in game.exe (25-55 phys + (level-1) x 15 per level bracket, HitShift 8, Vel 14, Range 200, S monster-missile-trace Q4; the Normal numbers equal d2d since the bracket fix, V read in the Act 1 audit); flight and the corpse eat (RegurgitatorEat FUN_005cdc10) not run"),
      c("UNTESTED", "V read", None, "RegurgitatorEat (do-func 108, calc1 33): eats the corpse it walked to, life back; d2d kRegurgitatorEat FUN_005cdc10 ported from reading, outcome never differenced"),
      UMODS + "; Riftwraith the Cannibal is a regurgitator2 superunique (bosses part)", "UNTESTED"))
A(fam("A4F5", "Doom Knight (doomknight1)", ["doomknight1"], [310], ["doomknight1"], "69-151", "2", "6 / 7",
      think_ok(3000, "DoomKnight think 3,000 cases 0 differ (V run); pure melee row, no skills"),
      NOMISS, c("MATCH", "V run", 3000, "no skills: the whole behaviour is the think plus A1, equal in the replay; run speed 7 comes from the think's pace (V run)"),
      UMODS + "; 17.4 percent of the Normal Act 4 room fill, the largest family", "MATCH"))
A(fam("A4F6", "Abyss Knight (doomknight2)", ["doomknight2"], [311], ["doomknight2"], "71-153", "2", "7 / 7",
      think_ok(3000, "AbyssKnight think 3,000 cases 0 differ (V run); the armor-up and the knight-near inputs are fed by d2d's game/ai/act4.cpp:188"),
      c("UNTESTED", "D", None, "DoomKnightMissile (do-func 148, FUN_005cdfb0) fires undeadmissile1 (poison EMin 10, Vel 20, Range 40, D) and MonBoneSpirit (monbonespirit magic EMin 10, Vel 12, Range 128, D): records and flight never run"),
      c("UNTESTED", "V read", None, "MonBoneArmor (do-func 18, self state bonearmor) and MonBoneSpirit (do-func 10) cast cadence and absorb value ported by reading; the absorb amount is not compared"),
      UMODS, "UNTESTED"))
A(fam("A4F7", "Oblivion Knight (doomknight3; also the minion class doomknight1)", ["doomknight3"], [312], ["doomknight3"], "69-153", "2", "8 / 7",
      think_ok(3000, "OblivionKnight think 3,000 cases 0 differ (V run); the knight-within-50 search for Bestow is fed by d2d's game/ai/act4.cpp, not by the replay"),
      c("UNTESTED", "D", None, "DoomKnightMissile undeadmissile1 poison and MonBoneSpirit as the Abyss Knight (D); records and flight never run"),
      c("UNTESTED", "V read", None, "Decrepify (do-func 30: auratargetstate decrepify, halves the hero's walk/run), Bestow (do-func 96 FUN_005cc840: heals the knight it is at), MonCurseCast (do-func 112 FUN_005ce2b0: one of five curses on rand(5)); curse put rule differs for monsters as targets only (S MA11); outcomes never differenced"),
      UMODS + "; Lord De Seis is a doomknight3 superunique (bosses part)", "UNTESTED"))
A(fam("A4F8", "Megademon line: Balrog, Pit Lord, Venom Lord (megademon1-3)", ["megademon1", "megademon2", "megademon3"], [360, 361, 362],
      ["megademon2", "megademon3"], "51-101", "2", "10 / 16",
      think_ok(3000, "Megademon think 3,000 cases 0 differ (V run)"),
      c("UNTESTED", "D", None, "MegademonInferno (do-func 95, d2d kMonsterBreath FUN_005cc4e0, the Fetish inferno's function): missile megademoninferno fire EMin 3 (D, HitShift 8, Vel 12, Range 30); damage record, flight and burning state never run (the Venom Lord is 9.4 percent of the room fill)"),
      c("UNTESTED", "V read", None, "the inferno's per-frame flames, ground fire and the burning state it puts on the hero (stat/state 0xc inferno) ported from reading only; fire resist 70 of the row is data (D), not a behaviour"),
      UMODS + "; Winged Death and Infector of Souls are megademon3 superuniques (bosses part)", "UNTESTED"))
A(fam("A4F9", "Burning Soul (willowisp3)", ["willowisp3"], [120], ["willowisp3"], "36-153", "2", "15 / 15",
      c("MATCH", "V run", 3000, "WillOWisp think 3,000 cases 0 differ on the reachable dance states (seed 20261208); unrestricted scenes 47 of 3,000 differ, all in a state the think never writes (word 3 = 0, I; S covmonai2 finding 4)"),
      c("UNTESTED", "D", None, "Skill1 Chain Lightning (do-func 26, SC mode): chainlightning missile has no damage columns (D, Vel 30, Range 25); the hop pick is equal (150,000 cases, S ch_pick) but the monster cast's damage and the candidate set are not"),
      c("UNTESTED", "V read", None, "the wisp's step table dance and its Chain Lightning damage scale (calc1 ln34 / 5) read only"),
      UMODS, "UNTESTED"))
A(fam("A4F10", "Damned (bighead5)", ["bighead5"], [14], ["bighead5"], "71-106", "2", "7 / 7",
      c("MATCH", "S", 1500, "Bighead think 1,500 cases 0 differ (S covmonai2 F4, older d2d; Act 1 chart F12 equal); not in this run's generator (the upstream mon_ais.py has no Bighead row, addressed by 0x5eff50 in covmonai2)"),
      c("UNTESTED", "D", None, "MissA2 bighead5: elemental lightning, no physical part (D: SrcDamage 128, EType ltng, HitShift 8, Vel 16, Range 40), so not blockable (I); record and flight never run"),
      c("MATCH", "S", None, "closes in above aip1 percent life, backs off below (S covmonai2, Act 1 audit F12)"),
      UMODS, "MATCH"))
A(fam("A4F11", "Dark Familiar (batdemon5)", ["batdemon5"], [140], ["batdemon5"], "65-101, A2 106-165", "2", "12 / 12",
      think_ok(3000, "BatDemon think 3,000 cases 0 differ (V run)"),
      NOMISS,
      c("UNTESTED", "V read", None, "flight modes S2 / S3 / S4 and whether it can be hit aloft: unit flags not read here (same open item as the Act 2 Desert Wing, A2B-F14)"),
      UMODS, "UNTESTED"))
A(fam("A4F12", "World Killer (sandmaggot5) with eggs and young (maggotegg5, maggotbaby5)", ["sandmaggot5", "maggotegg5", "maggotbaby5"], [72, 194, 184],
      ["sandmaggot5"], "89-189", "2", "4 / 4 (egg 1, young 6)",
      think_ok(9000, "SandMaggot 3,000, MaggotEgg 3,000 and MaggotLarva 3,000 cases 0 differ (V run, seeds 20261206 and 20261207)"),
      c("UNTESTED", "D", None, "MissA2 goospit5: physical 3-5 + (level-1) x 4 bracket, poison EMin 8 (D, HitShift 1, Vel 10, Range 24); the poison is the attack (Act 2 trace D3, read not run); record and flight never run"),
      c("UNTESTED", "V read", None, "MagottUp / Down / Lay burrow, emerge spot FUN_005cb170 and egg lay FUN_005cb3c0, hatch FUN_005cafa0: ported by reading (the same open item as the Act 2 maggots A2B-F8, A2C-C14); outcome never run"),
      UMODS, "UNTESTED"))
A(fam("A4F13", "Urdar (blunderbore4, PinHead AI)", ["blunderbore4"], [189], ["blunderbore4"], "76-136, A2 121-151", "4", "8 / 8",
      think_ok(3000, "PinHead think 3,000 cases 0 differ (V run)"),
      NOMISS,
      c("UNTESTED", "V read", None, "Smite (do-func 150, FUN_005ce9f0): A2 damage, stun calc2 frames, knockback; not run on the game side (same item as A2C-C10, where the verdict is MATCH because the think is the melee)"),
      UMODS, "MATCH"))
A(fam("A4F14", "Trapped Soul (trappedsoul1, trappedsoul2)", ["trappedsoul1", "trappedsoul2"], [403, 404], ["trappedsoul1", "trappedsoul2"], "16-37", "2", "0 / 0",
      think_ok(3000, "TrappedSoul think 3,000 cases 0 differ (V run, seed 20261209; also S covmonai2 3,000); skills fire in S1 / S2 modes"),
      c("NA", "D", None, "no MissA; the soul's skills are Skill rows with no missile (D)"),
      c("UNTESTED", "V read", None, "stationary, drains on contact in the original (I); d2d's drain / hit rule for the soul is not compared; the bot treats 'soul' names as explode-range (internal/combat/target.go:79)"),
      "fixed placement units in the room fill (13 and 14 per level), no uniques", "UNTESTED"))
A(fam("A4F15", "Hell Meteor (hellmeteor, River of Flame)", ["hellmeteor"], [153], ["hellmeteor"], "none", "2", "0 / 0",
      think_ok(3000, "HellMeteor think 3,000 cases 0 differ (V run, seed 20261209); an object-like AI that fires skill rolls (375 of 3,000 cases cast)"),
      c("UNTESTED", "D", None, "its missile (hellmeteor skill row) not read or run; damage record U"),
      c("UNTESTED", "U", None, "meteor timing, area, and fall damage never compared; placement in the room fill 6 per seed (V run) on River of Flame only"),
      "none", "UNTESTED"))

# bosses part: single rows, weights null
BOSS = []
B = BOSS.append
B(fam("A4B1", "Izual (izual, Plains of Despair; quest boss)", ["izual"], [256], ["izual"], "132-237", "0", "10 / 16",
      think_ok(3000, "Izual think 3,000 cases 0 differ (V run, seed 20261206; S covmonai2 F1 3,000 0 differ, older d2d); aidel 15 / 12 / 8 by difficulty (D)"),
      c("UNTESTED", "D", None, "Frost Nova (Skill1, do-func 22, SC mode, level 8): frostnova missile has no damage columns (D, Vel 24, Range 14); the skill's cold damage record, the freeze length it puts on the hero and the chill never run for this caster"),
      c("UNTESTED", "V read", None, "first-think greeting (a4q1 dialog), the melee-or-nova choice read in covmonai2 Q2; hero-kill and death-quest events not run; cold 75 and physical 30 resist (D)"),
      "not applicable (act-boss row, no mods in Normal)", "UNTESTED", "bosses"))
B(fam("A4B2", "Diablo (diablo, Chaos Sanctuary; act boss)", ["diablo"], [243], ["diablo"], "77-197 (A1TH 313)", "0", "6 / 6",
      c("MATCH", "V run", 3000, "Diablo 0 of 3,000 differ on upstream main 32caac4 (card act345refresh, seed 20261207); was 72 of 3,000 at the fork head (seed 20261206): fixed upstream by 39b189c6 (2026-12-06: the solo Bone Prison difficulty gate, the null-target unit, the portal-prison arguments), the signature of covmonai2 D4 / D5"),
      c("UNTESTED", "D", None, "seven skills: DiabLight (Lightning Hose, do-func 152, diablight ltng EMin 25, Vel 20), DiabCold (100, nova), DiabFire (22, diabfire fire EMin 20, Vel 30), DiabWall (102), DiabRun (103), PrimeFirewall (24) and DiabPrison (104): records and flights never run"),
      c("UNTESTED", "V read", None, "weighted chooser over 17 acts (covmonai2 Q2) equal in the replay except D4 / D5; the skills' outcomes, Bone Prison fitting (FUN_005b34c0 dry run) and the seal / spawn event never run; DamageRegen 0, resists 33 fire / light / cold, 50 poison (D)"),
      "not applicable (act-boss row)", "UNTESTED", "bosses"))
B(fam("A4B3", "Hephasto the Armorer (superunique 41, class hephasto, Smith AI; River of Flame)", ["hephasto"], [409], ["hephasto"], "151-226", "0", "8 / 8",
      think_ok(3000, "Smith AI think 3,000 cases 0 differ (V run, seed 20261206); the same think as the Act 1 Smith"),
      NOMISS,
      c("MATCH", "V read", None, "no skills (D); superunique mods 27 and 30 rolled at spawn (see uniques); Normal row 760 life, no regeneration (D); placed once per seed on River of Flame (V run, room fill)"),
      "the superunique mod inits 27 and 30 equal (S MA06); the runtime effects of both U; stats unit of class 409 is flagged 0xb in the room fill (V run)", "MATCH", "bosses"))
B(fam("A4B4", "Chaos Sanctuary seal bosses: Grand Vizier of Chaos (fingermage3), Lord De Seis (doomknight3), Infector of Souls (megademon3)", ["fingermage3", "doomknight3", "megademon3"], [306, 312, 362],
      ["fingermage3", "doomknight3", "megademon3"], "51-153", "2", "8-10 / 7-16",
      c("MATCH", "V run", 9000, "the three classes' thinks 3,000 cases each 0 differ (V run)"),
      c("UNTESTED", "D", None, "class skills as A4F3, A4F7 and A4F8; records and flights never run"),
      c("UNTESTED", "U", None, "the seal opens the boss and its group (5 to 9 units, superuniques.txt, D); which seal wakes which pack and the units' mods Mod1 5 / Mod2 9, 5 / 30 / 24, 6 / 27 are not read in game.exe or d2d here"),
      "superunique mod inits equal (S MA06); runtime effects U; seal-triggered spawn not compared", "UNTESTED", "bosses"))
B(fam("A4B5", "Act 4 field superuniques: Winged Death (megademon3), The Tormentor (willowisp3), Taintbreeder (vilemother2), Riftwraith the Cannibal (regurgitator2)", ["megademon3", "willowisp3", "vilemother2", "regurgitator2"], [362, 120, 299, 308],
      ["megademon3", "willowisp3", "vilemother2", "regurgitator2"], "51-182", "2", "7-15",
      c("MATCH", "V run", 12000, "the four classes' thinks 3,000 cases each 0 differ (V run)"),
      c("UNTESTED", "D", None, "class skills as the plain rows (A4F2, A4F4, A4F8, A4F9); records and flights never run"),
      c("UNTESTED", "U", None, "which Act 4 level places each of the four (superuniques.txt has no area column: placement comes from the level maps, not read here); the group of 5 to 8 units per boss (D)"),
      "mod inits equal (S MA06); runtime effects U", "UNTESTED", "bosses"))


def main():
    families = FAMS + BOSS
    out = {
        "title": "Act 4 monster fidelity chart data", "date": "2026-12-06", "card": "act4fid",
        "sources": ["docs/research/act4-monster-fidelity-2026-12-06.md"],
        "target": "classic 1.14d vs d2d fork head c8e3eeeab (the same line as the Act 1 night run); Normal only",
        "kill_mix": {"logs": 0, "kills": 0, "unattributed_pct": 0.3,
                     "caveat": "no Act 4 kill logs: weights are the share of units in game.exe's own room fill of the five Act 4 Normal levels (6 seeds, ms_spawn.py), a population share, not a kill share; the 0.3 percent left is Izual, Hephasto and the Malachai NPC"},
        "value_legend": {"MATCH": "compared or read and equal", "DEVIATES": "a difference was found", "UNTESTED": "not compared, or only a part compared (see partial)", "NA": "the layer does not apply to the family"},
        "tag_legend": {"V run": "game.exe's own code run against d2d, counts cited", "V read": "read in disassembly or source", "S": "an existing trace or upstream proof, not re-run", "D": "data tables", "I": "inferred", "U": "unverified"},
        "layers": ["stats", "think", "wake", "melee_roll", "cadence", "missiles_flight", "status_effects", "regeneration", "velocity", "special", "uniques_champions"],
        "families": families,
    }
    tally = {}
    for f in families:
        tally[f["verdict"]] = tally.get(f["verdict"], 0) + 1
    path = os.path.join(DATA, "act4-fidelity-chart.json")
    with open(path, "w") as fh:
        json.dump(out, fh, indent=1)
        fh.write("\n")
    print("wrote", path, len(families), tally, "levels weight sum", round(sum(f["weight"] or 0 for f in families), 4))


if __name__ == "__main__":
    main()
