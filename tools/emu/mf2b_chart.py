#!/usr/bin/env python3
"""monfid2b: writes docs/research/data/act2-b-fidelity-chart.json (families x layers) for the Act 2 dungeon levels.

    python3 -I tools/emu/mf2b_chart.py > docs/research/data/act2-b-fidelity-chart.json

Cell = {v: MATCH|DEVIATES|UNTESTED|NA, tag: V run|V read|S|I|U|D, n: count or 0, note}. weight = spawn weight percent (I, mf2b_weights.py).
The data is edited here, in one place; the trace doc (act2-monster-fidelity-b-dungeons-2026-12-05.md) quotes it."""
import json

LAYERS = ["stats", "think", "wake", "melee_roll", "melee_element", "cadence_rate_recovery", "cadence_loop", "missile_record",
          "missile_flight", "status_effects", "regeneration", "velocity", "special_mechanics", "uniques_champions"]


def c(v, tag, n=0, note=""):
    return {"v": v, "tag": tag, "n": n, "note": note}


NA = c("NA", "D", 0, "no such part in this family")
GLOBAL = {
    "stats": c("MATCH", "V run", 242220, "rows x 3 difficulties x levels (R1); 85,213 real Normal units 0 differ (R3) (monster-stats-trace)"),
    "wake": c("MATCH", "V run", 141088, "stand / search 141,088 and aidel 55,268 cases 0 differ (mon-wake-trace); room reach U (L12)"),
    "melee_roll": c("MATCH", "V run", 100000, "physical roll, to-hit, get-hit 100,000 / 100,000 / 100,672 cases 0 differ (monster-attack-trace)"),
    "cadence_rate_recovery": c("MATCH", "V run", 100000, "mode rate 100,000 and get-hit length 110,836 cases 0 differ at the fork head (act1 doc section 14)"),
    "cadence_loop": c("UNTESTED", "U", 0, "action frame comes from AnimData (D equal); the fight loop was never differenced"),
    "velocity": c("MATCH", "V run", 122646, "122,646 cases x 2 seeds 0 mismatches (fid-monster-move); base 75 percent at the head"),
    "status_effects": c("UNTESTED", "S", 0, "freeze, chill, Static Field equal (MA11); poison, stun not re-run; the put rule of curses differs (covstates2)"),
    "uniques_champions": c("MATCH", "V run", 157618, "mod inits 157,618 cases 0 differ (MA06); runtime effects UNTESTED (act1 doc F20)"),
}


def think(ai, addr, runs, ci, head_text, note=""):
    n = runs
    v = "MATCH" if runs else "UNTESTED"
    tag = "V run" if runs else "S"
    return c(v, tag, runs or ci, f"{ai} {addr}: " + (f"{runs} cases vs the old d2d 0 differ" if runs else f"no own run; head CI corpus {ci} cases") + f"; head text {head_text}; head replay pending (night run)" + (". " + note if note else ""))


FAMILIES = [
    dict(id="F1", name="Skeleton (skeleton4 Burning Dead, skeleton5 Horror)", ai="Skeleton", weight=6.2, levels="Sewers 1-3, Stony Tomb 1-2",
         cells=dict(think=think("Skeleton", "5efcf0", 3000, 36, "= Act 1 night run, 0 differ at the head"),
                    melee_element=c("UNTESTED", "I", 0, "El1 fire 50 percent 22-55 percent of MonLvl damage on A1 (skeleton4); El1 ltng 60 percent on A2 (skeleton5); d2d rolls whole points"),
                    missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "stat 0x4a at spawn, applied each frame at the head (monsters.cpp:303, strike.cpp:1031); DamageRegen 2"),
                    special_mechanics=c("MATCH", "V read", 0, "SkeletonRaise slot is a spawn skill; the think never casts it (act1.hpp Skeleton)"))),
    dict(id="F2", name="Skeleton Archer (sk_archer4 Burning Dead Archer, sk_archer5 Horror Archer)", ai="SkeletonBow", weight=7.2, levels="Sewers 1-2, Harem 2, Palace Cellar 1-3",
         cells=dict(think=think("SkeletonBow", "5f6070", 3000, 0, "= Act 1 night run, 0 differ at the head (pace corpus)"),
                    melee_element=c("UNTESTED", "I", 0, "El1 fire 100 percent 25-55 percent (sk_archer4), ltng 5-80 percent (sk_archer5) on A1; d2d whole points"),
                    missile_record=c("MATCH", "V run", 213, "skbowarrow4 fire 7-17 NM, skbowarrow5 lightning, ToHit set (monster-missile-trace rows 79-80); record closed at the head (C7, V read)"),
                    missile_flight=c("UNTESTED", "U", 0, "flight, aim, collision never differenced (L6)"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V read", 0, "keeps distance, shoots aip1 percent; no line test in the think (monsterskill Q5)"))),
    dict(id="F3", name="Skeleton Mage (8 ids: skmage_pois3/4, cold4, fire3/4, ltng3/4)", ai="SkeletonMage", weight=8.4, levels="Sewers 3, Stony Tomb 1-2, Harem 2, Palace Cellar 1-3",
         cells=dict(think=think("SkeletonMage", "5f96c0", 0, 48, "head act1.hpp:280", "SkeletonMage was never run (covmonai2 dead end 8)"),
                    melee_element=c("UNTESTED", "I", 0, "El1 100 percent on A1 (pois 33, cold 60-110, fire 70-120, ltng 40-150 percent) but the mage shoots; the El rows ride its missile (monster-missile D3)"),
                    missile_record=c("MATCH", "V run", 213, "skmage1 poison cloud (no physical, 23.4 / 78.1 / 195.3 per 25 frames), skmage2 cold, skmage3 fire, skmage4 lightning; unblockable (monster-missile-trace rows 62-71); head closed (C7)"),
                    missile_flight=c("UNTESTED", "U", 0, "flight and aim (L6); skmage1 leaves a poison cloud"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V read", 0, "SkeletonRaise slot is never cast by the think; close in to aip2, back off 5, shoot aip1 percent"))),
    dict(id="F4", name="Sand Raider (sandraider1 Sand Raider, sandraider3 Invader)", ai="SandRaider", weight=7.2, levels="Sewers 1-2, Harem 2, Palace Cellar 1-3",
         cells=dict(think=think("SandRaider", "5f0700", 1500, 133, "identical to the f8aab0e8 text except walk0 renamed walk_in"),
                    melee_element=c("UNTESTED", "I", 0, "S1 fire 100 percent 100-130 percent of MonLvl damage on the Fire Hit swing (the biggest hit of the family)"),
                    missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("UNTESTED", "V read", 0, "Fire Hit (srvstfunc 42, FUN_005cae40): the hit is its S1 damage; ported with addresses, never run; overlay and state 0x5a / 0x5b timing in the think V run"))),
    dict(id="F5", name="Dune Beast (baboon1)", ai="Baboon", weight=4.7, levels="Harem 2, Palace Cellar 1-3",
         cells=dict(think=think("Baboon", "5f0cd0", 1500, 114, "identical", "flee under aip1 percent life swaps regeneration (stat 0x4a effect), pace Run / Velocity"),
                    melee_element=NA, missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2; the think adds aip5 / 8 of it while fleeing (effect compared in the run)"),
                    special_mechanics=c("MATCH", "V run", 1500, "flee, regen swap and circle in the think run; Vel 7 Run 12"))),
    dict(id="F6", name="Huntress (pantherwoman1)", ai="PantherWoman", weight=1.6, levels="Sewers 3",
         cells=dict(think=think("PantherWoman", "5f22b0", 1500, 30, "identical", "aip1 percent runs in at pace 75, walks to kin past aip3"),
                    melee_element=NA, missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V run", 1500, "run pace 75 in the think; kin search is the feed (U, L12)"))),
    dict(id="F7", name="Spear Cat (slinger2)", ai="PantherJavelin", weight=4.4, levels="Halls of the Dead 1-3",
         cells=dict(think=think("PantherJavelin", "5e1080", 1500, 30, "identical"),
                    melee_element=c("UNTESTED", "I", 0, "El1 cold with no chance or damage in the row: d2d turns it into type -2 and skips it"),
                    missile_record=c("MATCH", "V run", 213, "pantherjav2: 5-12 / 15-26 / 38-64 physical, ToHit set, blockable (monster-missile-trace row 82)"),
                    missile_flight=c("UNTESTED", "U", 0, "javelin vel 20 range 80: flight and aim (L6)"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V run", 1500, "back off 16 under 8, keeps aip6 range"))),
    dict(id="F8", name="Maggots (sandmaggot1 Sand Maggot, sandmaggot2 Rock Worm) with their eggs, larvae and Coldworm's queen row", ai="SandMaggot", weight=6.9, levels="Maggot Lair 1-3",
         cells=dict(think=think("SandMaggot", "5f1800", 1500, 12, "identical", "egg 5f6530, larva 5f6220 and queen 5f9cf0 also 1,500 each 0 differ; queen corpus 24 cases"),
                    melee_element=NA,
                    missile_record=c("MATCH", "V run", 213, "goospit1/2 poison cloud, physical 0.1-0.2, HitShift 1 and the row element closed at the head (C7, V read); monster-missile D2 / D3"),
                    missile_flight=c("UNTESTED", "U", 0, "spit vel 10 range 24; cloud lingering"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("UNTESTED", "V read", 0, "burrow (MagottDown), emerge spot (FUN_005cb170 mask 0x1c09), egg lay two subtiles toward the target (FUN_005cb3c0), hatch calc1 larvae (FUN_005cafa0): ported with addresses, outcome never run"))),
    dict(id="F9", name="Black Locusts (swarm2)", ai="Swarm", weight=3.5, levels="Maggot Lair 1-3",
         cells=dict(think=think("Swarm", "5f2460", 1500, 18, "identical"),
                    melee_element=c("DEVIATES", "V read", 0, "El1 stam (Stamina Drain, ElemTypes.txt D) 60 percent 72-90 percent of MonLvl damage on A1: d2d maps it to type -2 and never applies it (monsters.cpp:321, combat.cpp:1226); game side I; direction EASIER"),
                    missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V read", 0, "Swarm Move (seq_swarmmove) is walk then swing; the think casts no skill (ai.cpp:1720)"))),
    dict(id="F10", name="Scarabs (scarab1 Dung Soldier, scarab2 Sand Warrior, scarab3 Scarab)", ai="Scarab", weight=9.0, levels="Stony Tomb 1-2, Maggot Lair 1-3",
         cells=dict(think=think("Scarab", "5f2540", 1500, 54, "identical except walk0 renamed walk_in", "group charge command; rally effect"),
                    melee_element=c("UNTESTED", "I", 0, "El1 ltng 20-25 percent 9-27 percent of MonLvl damage on A1"),
                    missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2 / 3 / 4: scarab3 regenerates 4 / 4096 of its life per frame, about 2.4 percent per second"),
                    special_mechanics=c("UNTESTED", "V read", 0, "Jab (srvdofunc 7, FUN_005db2d0): S1 hit; group charge rides the leader feed (L12)"))),
    dict(id="F11", name="Mummies (mummy1 Dried Corpse, mummy2 Decayed, mummy3 Embalmed)", ai="Mummy", weight=10.9, levels="Sewers 1-3, Halls of the Dead 1-3, Claw Viper Temple 1-2",
         cells=dict(think=think("Mummy", "5f2850", 1500, 36, "identical"),
                    melee_element=c("UNTESTED", "I", 0, "El1 poison 10 percent 33 percent x10 over Dur 200 (Hell 400): d2d `resisted(roll x 10)` over dur x 2 ticks; game unit U"),
                    missile_record=NA, missile_flight=NA,
                    status_effects=c("UNTESTED", "S", 0, "poison resistance 70 (D); poison stun not re-run"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("MATCH", "V read", 0, "plain melee, no skill"))),
    dict(id="F12", name="Greater Mummy (unraveler1 Hollow One, unraveler2 Guardian) and Radament (class 229)", ai="GreaterMummy", weight=11.2, levels="Halls of the Dead 1-3, Claw Viper Temple 1-2; Radament Sewers 3",
         cells=dict(think=think("GreaterMummy", "5f2b10", 1500, 42, "identical", "casts Bestow on a hurt kin, raises a corpse, UnHolyBolt"),
                    melee_element=c("UNTESTED", "I", 0, "El1 poison 15-20 percent 116-160 percent over Dur 1000-1100 on A1"),
                    missile_record=c("MATCH", "V run", 213, "mummy1/2 poison cloud 7.0 / 14.1 per frame set, unholybolt2 magic 3-7 (rows 51, 52, 59); Radament mummy4 / unholybolt1"),
                    missile_flight=c("UNTESTED", "U", 0, "unholybolt vel 12 range 40, cloud"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 3 (Radament 0)"),
                    special_mechanics=c("UNTESTED", "V read", 0, "Resurrect2 corpse pick (low undead, within aip5, Radament aip5 + 10) and place test FUN_005fd470 mask 0x3c01 read two ways; raised unit full life, flags 0x4020000; Bestow heal; none run"),
                    uniques_champions=c("UNTESTED", "U", 0, "Radament: fixed life 498, think is this row's with a wider reach; superunique 10; kill drops Book of Skill (quest)"))),
    dict(id="F13", name="Claw Viper (clawviper2 Claw Viper, clawviper3 Salamander) and Fangskin", ai="ClawViper", weight=9.5, levels="Claw Viper Temple 1-2",
         cells=dict(think=think("ClawViper", "5f1b60", 1500, 66, "identical", "SerpentCharge needs path mask 0xc01 (charge_line prep)"),
                    melee_element=c("UNTESTED", "I", 0, "El1 ltng 100 percent 5-120 percent (clawviper2, the widest roll in the list) and fire 50-91 percent (clawviper3) on A1"),
                    missile_record=NA, missile_flight=NA,
                    status_effects=c("UNTESTED", "S", 0, "cold resistance 20 / 40 (D)"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2"),
                    special_mechanics=c("UNTESTED", "V read", 0, "SerpentCharge (srvstfunc 31, FUN_005cf6b0): runs at the target at Run 10 / 12, swings at the end; usable test (path) fed by charge_line; charge hit FUN_005cf900; none run"),
                    uniques_champions=c("UNTESTED", "U", 0, "Fangskin (superunique 12, clawviper3 class) guards the altar; mods inits MATCH, runtime U"))),
    dict(id="F14", name="Desert Wing (batdemon1)", ai="BatDemon", weight=4.4, levels="Halls of the Dead 1-3",
         cells=dict(think=think("BatDemon", "5f5040", 1500, 18, "identical except walk0 renamed walk_in", "rise, drop, flee states with a regeneration swap"),
                    melee_element=c("UNTESTED", "I", 0, "El1 ltng 65 percent 70-100 percent on A2"),
                    missile_record=NA, missile_flight=NA,
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 2; the think raises it by aip5 / 8 while aloft (effect compared)"),
                    special_mechanics=c("UNTESTED", "V read", 0, "flight modes S2 / S3 / S4 and whether it can be hit aloft: unit flags not read here"))),
    dict(id="F15", name="Blunderbore (blunderbore1)", ai="PinHead", weight=4.7, levels="Harem 2, Palace Cellar 1-3",
         cells=dict(think=think("PinHead", "5f6340", 1500, 24, "identical"),
                    melee_element=NA, missile_record=NA, missile_flight=NA,
                    status_effects=c("UNTESTED", "S", 0, "Smite stuns the hero (calc2 frames); stun on a player not run"),
                    regeneration=c("MATCH", "V read", 0, "DamageRegen 4 (life 160-200): about 2.4 percent per second"),
                    special_mechanics=c("UNTESTED", "V read", 0, "Smite (srvdofunc 150, FUN_005ce9f0): A2 damage, knockback, calc2 frames of stun; applied at ai.cpp:2998"))),
    dict(id="F16", name="Act 2 dungeon superuniques (Radament, Bloodwitch the Wild, Fangskin, Coldworm the Burrower, Fire Eye, Leatherarm) and champions", ai="class think", weight=0.0, levels="by preset; U where",
         cells=dict(think=c("MATCH", "V run", 1500, "their class think is the family's; Coldworm queen 5f9cf0 0 of 1,500"),
                    missile_record=NA, missile_flight=NA, melee_element=c("UNTESTED", "U", 0, "mod elements ride every blow (boss enchants stack, head combat.cpp:1236)"),
                    special_mechanics=c("UNTESTED", "U", 0, "Coldworm's maggot spawns and the unique placement are presets (U); death explosions and Teleport of unique mods untested"),
                    uniques_champions=c("UNTESTED", "V run", 157618, "mod inits 157,618 cases 0 differ (MA06); runtime effects never run"))),
]


VERDICT = {"F1": "MATCH", "F2": "MATCH", "F3": "UNTESTED", "F4": "UNTESTED", "F5": "MATCH", "F6": "MATCH", "F7": "MATCH", "F8": "UNTESTED",
           "F9": "DEVIATES", "F10": "UNTESTED", "F11": "MATCH", "F12": "UNTESTED", "F13": "UNTESTED", "F14": "UNTESTED", "F15": "UNTESTED",
           "F16": "UNTESTED"}


def main():
    rows = []
    for f in FAMILIES:
        cells = {}
        for layer in LAYERS:
            cells[layer] = f["cells"].get(layer) or GLOBAL.get(layer) or NA
        rows.append({"id": f["id"], "verdict": VERDICT[f["id"]], "family": f["name"], "ai": f["ai"], "weight_pct": f["weight"], "levels": f["levels"], "cells": cells})
    out = {"schema": "families x layers; cell {v: MATCH|DEVIATES|UNTESTED|NA, tag: V run|V read|S|I|U|D, n, note}; weight_pct = spawn weight percent of the Act 2 dungeon levels (I)",
           "card": "monfid2b", "date": "2026-12-05", "fork_head": "didle/navtruth-20261204 c8e3eeeab", "layers": LAYERS, "families": rows}
    print(json.dumps(out, indent=1))


if __name__ == "__main__":
    main()
