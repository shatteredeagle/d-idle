#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp58: compare d58_hf_game.py's OUT (game.exe, skill levels 0..24 x 3 difficulties) with d58_hf_d2d's output (d2d eval_calc), and print the
level each side uses for Duriel's aura per difficulty.   d58_hf_cmp.py GAME_OUT D2D_OUT"""
import sys

g, ulvl = {}, {}
for l in open(sys.argv[1]):
    if l.startswith("# start"):
        ulvl[len(ulvl)] = int(l.split("stat 0x15f")[1].split(",")[0])
    if l[0] == "#": continue
    t = l.split(); g[(int(t[0]), int(t[1]))] = tuple(int(t[i]) for i in (3, 5, 7, 9))
d, aura = {}, {}
for l in open(sys.argv[2]):
    t = l.split()
    if t and t[0] == "L": d[int(t[1])] = tuple(int(t[i]) for i in (2, 4, 6, 8))
    if t and t[0] == "D": aura[int(t[1])] = int(t[3])
bad = sum(1 for (df, lv), v in g.items() if d[lv] != v)
print(f"{len(g)} (difficulty, level) cases of range + three aurastat values: {bad} differ")
for df in range(3):
    gl, dl = ulvl[df], aura[df]
    print(f"diff {df}: game.exe aura level {gl} -> range/slow {g[(df, gl)]}; d2d aura level {dl} -> {d[dl]}")
