#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: what the attack-rating difference of a Fire Hit swing does to the hit chance of a hero (D: the formula of FUN_0057d9b0, proven equal to d2d's
hit_chance by monster-attack-trace; the heroes are illustrative: level and defence are inputs, not measurements).
    d61_effect.py GAME.txt D2D.txt   ->  rows  id diff level game_AR d2d_AR | chance at (hero level, defence) ..."""
import sys

def chance(ar, df, alvl, dlvl):
    c = ar / (ar + df) * 2 * alvl / (alvl + dlvl) * 100 if ar + df > 0 else 95
    return max(5, min(95, c))

game = {}
for ln in open(sys.argv[1]):
    p = ln.split("\t")
    game[(int(p[0]), p[1])] = (int(p[2]), int(p[3]), int(p[4]), int(p[12]), p[13].strip())
d2d = {}
for ln in open(sys.argv[2]):
    p = ln.split()
    if len(p) == 14 and p[0].isdigit(): d2d[(int(p[0]), p[1], int(p[2]))] = int(p[8])
heroes = [(20, 150), (20, 300), (30, 300), (30, 600), (60, 1000)]
print("id diff mon_level | game_roll_AR d2d_roll_AR | hit chance game / d2d (percent) at (hero level, defence): " + "  ".join(f"({a},{b})" for a, b in heroes))
for (d, mid), (lvl, ar1, dex, bonus, skill) in sorted(game.items()):
    if skill != "Fire_Hit" or int(mid[len("sandraider"):]) not in (1, 3, 5, 6, 10): continue
    g_ar = ar1 + 5 * dex + bonus; d_ar = d2d[(d, mid, lvl)]
    cells = " ".join(f"{chance(g_ar, df, lvl, hl):5.1f}/{chance(d_ar, df, lvl, hl):5.1f}" for hl, df in heroes)
    print(f"{mid} {d} {lvl} | {g_ar} {d_ar} | {cells}")
