#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp59: compare game.exe's Smite stun record (d59_smite_game.py) with d2d's rule (d59_smite_d2d.cpp).
    d59_smite_cmp.py smite_game.txt smite_d2d.txt
game line: diff id level unit_level stun flags res TAG ; d2d line: U|S diff id level calc2 el_stun d2d_stun.
Both sides keyed (diff, id, level, kind): the game's UNITLVL line is d2d's U line, SWEEP the S lines. Also prints the game's stun against calc2 and
the El stun: `calc2 > 0` -> record stun = calc2 (El ignored); `calc2 == 0` -> the El stun fills it."""
import sys

game = {}
for l in open(sys.argv[1]):
    if l.startswith("#"): continue
    t = l.split()
    if len(t) < 8 or t[4] == "NO_RECORD": print("game line:", l.strip()); continue
    game[(int(t[0]), t[1], int(t[2]), "U" if t[7] == "UNITLVL" else "S")] = int(t[4])
d2d = {}
for l in open(sys.argv[2]):
    t = l.split()
    if len(t) != 7: continue
    d2d[(int(t[1]), t[2], int(t[3]), t[0])] = (int(t[4]), int(t[5]), int(t[6]))
n = bad = replace_vs_max = 0
rows = []
for k, g in sorted(game.items()):
    d = d2d.get(k)
    if d is None: print("no d2d line", k); bad += 1; continue
    n += 1
    calc2, el, ds = d
    exp_game = calc2 if calc2 > 0 else el      # game.exe's reading: the record carries calc2 first; the El stun only fills an empty one
    if exp_game != g: print("READING WRONG", k, "game", g, "reading", exp_game)
    if g != ds:
        bad += 1; rows.append(f"DIFF {k} game {g} d2d {ds} (calc2 {calc2} el_stun {el})")
    if el > 0 and 0 < calc2 < el: replace_vs_max += 1
print(f"{n} cases, {bad} differ; cases where max() and replace differ (0 < calc2 < El stun): {replace_vs_max}")
print("\n".join(rows[:60]))
sys.exit(1 if bad else 0)
