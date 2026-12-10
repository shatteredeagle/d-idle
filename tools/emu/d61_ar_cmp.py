#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: join d61_ar_game.py (game.exe) with d61_ar_d2d (d2d) on (difficulty, id, level) and count the differences.
    d61_ar_cmp.py GAME.txt D2D.txt [OUT_DIFFS]
Checks (d2d = its Fire Hit / Jab swing, ai.cpp: s1_strike):
  A1  : d2d to_hit (A1) = game AR as spawned (stat 0x13)                     -> the table columns agree
  S1  : d2d to_hit_s1   = game AR after the S1 overlay
  ROLL: d2d to_hit after s1_strike (to_hit_s1 + skill bonus) vs the AR the game rolls with: Fire Hit (FUN_005cae40: roll 0x5caed3, overlay 0x5caf08 after it) the A1 AR as spawned,
        Jab (FUN_005db2d0: overlay 0x5db358, roll 0x5db36c after it) the S1 AR; + 5 x dex + the same bonus: THE claim
  DMG : d2d s1_min / s1_max = game physical min / max after the S1 overlay; d2d a1_min / a1_max after s1_strike the same"""
import sys
from collections import Counter


def main():
    game = {}
    for ln in open(sys.argv[1]):
        p = ln.split("\t")
        d, mid, lvl = int(p[0]), p[1], int(p[2])
        game[(d, mid, lvl)] = dict(ar_a1=int(p[3]), dex=int(p[4]), mn=int(p[5]), mx=int(p[6]), ar_a2=int(p[7]), ar_s1=int(p[8]), s1mn=int(p[9]), s1mx=int(p[10]), slvl=int(p[11]), bonus=int(p[12]), skill=p[13].strip())
    d2d = {}
    for ln in open(sys.argv[2]):
        p = ln.split()
        if len(p) != 14 or not p[0].isdigit(): continue
        d2d[(int(p[0]), p[1], int(p[2]))] = dict(th=int(p[3]), th2=int(p[4]), th_s1=int(p[5]), slvl=int(p[6]), bonus=int(p[7]), th_after=int(p[8]), a1mn=int(p[9]), a1mx=int(p[10]), s1mn=int(p[11]), s1mx=int(p[12]), after_mn=int(p[13]))
    n = Counter(); bad = Counter(); lines = []
    for k, g in sorted(game.items()):
        d = d2d.get(k)
        if not d:
            n["no_d2d"] += 1; lines.append(f"NO d2d line {k}"); continue
        n["cases"] += 1
        checks = {
            "A1": g["ar_a1"] == d["th"],
            "S1": g["ar_s1"] == d["th_s1"],
            "bonus": g["bonus"] == d["bonus"] and g["slvl"] == d["slvl"],
            "ROLL": (g["ar_a1"] if g["skill"] == "Fire_Hit" else g["ar_s1"]) + 5 * g["dex"] + g["bonus"] == d["th_after"],
            "DMG_S1": (g["s1mn"], g["s1mx"]) == (d["s1mn"], d["s1mx"]),
            "DMG_after": (g["s1mn"], g["s1mx"]) == (d["after_mn"], d["s1mx"]),
        }
        for name, ok in checks.items():
            if not ok:
                bad[name] += 1
                if name in ("ROLL", "A1", "S1", "bonus") and bad[name] <= 40:
                    lines.append(f"{name} {k}: game AR_A1 {g['ar_a1']} AR_S1 {g['ar_s1']} dex {g['dex']} bonus {g['bonus']} {g['skill']} roll_AR {(g['ar_a1'] if g['skill'] == 'Fire_Hit' else g['ar_s1']) + 5 * g['dex'] + g['bonus']} | d2d th {d['th']} th_s1 {d['th_s1']} bonus {d['bonus']} th_after {d['th_after']}")
    print(f"cases {n['cases']} (no d2d line {n['no_d2d']}); differing: " + " ".join(f"{k} {bad[k]}" for k in ("A1", "S1", "bonus", "ROLL", "DMG_S1", "DMG_after")))
    if len(sys.argv) > 3: open(sys.argv[3], "w").write("\n".join(lines) + "\n")
    else: print("\n".join(lines[:12]))


main()
