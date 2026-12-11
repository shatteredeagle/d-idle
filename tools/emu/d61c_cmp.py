#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61c: compare game.exe's roll ratings (d61c_flurry.py) with d2d's (d61c_flurry_d2d), per row / difficulty / hit pattern.
    d61c_cmp.py GAME.txt D2D.txt [OUT_DIFFS]
Game line:  diff id level pattern dex N rolls(index:frame:AR:bonus:bit_natural:bit_used ...) block_branch N loss frames
Game roll total = AR + 5 * dex + bonus (the d61_ar_cmp formula). Compared: the first three rolls of a flurry row (rows with a 'flurry' sequence = 4 recorded rolls)
and the first roll of the other rows (2 recorded rolls); the last recorded roll of a swing is built and never applied. Also checked: the applied hits
(life loss frames) are the pattern's bits at the event rows (flurry frames 6, 14, 25; one-event rows frame 6)."""
import sys
from collections import Counter

def main():
    d2d = {}
    for ln in open(sys.argv[2]):
        p = ln.split()
        if len(p) != 7 or not p[0].isdigit(): continue
        d2d[(int(p[0]), p[1], int(p[2]), int(p[3]))] = [int(v) for v in p[4:7]]
    n = Counter(); bad = Counter(); lines = []
    for ln in open(sys.argv[1]):
        p = ln.rstrip("\n").split("\t")
        diff, mid, lvl, pat = int(p[0]), p[1], int(p[2]), int(p[3])
        dex = int(p[4].split()[1])
        rolls = [tuple(int(v) for v in r.split(":")[:6]) for r in p[5].split()]
        loss = [int(v) for v in p[7].split()[1].split(",")] if len(p[7].split()) > 1 else []
        applied = 3 if len(rolls) == 4 else 1
        key = (diff, mid, lvl, pat)
        if key not in d2d: n["no_d2d"] += 1; lines.append(f"NO d2d line {key}"); continue
        for k in range(applied):
            n["rolls"] += 1
            g = rolls[k][2] + 5 * dex + rolls[k][3]
            if g != d2d[key][k]:
                bad["ROLL"] += 1; lines.append(f"ROLL {key} roll {k}: game {g} (AR {rolls[k][2]} bonus {rolls[k][3]}) d2d {d2d[key][k]}")
        frames = [6, 14, 25] if len(rolls) == 4 else [6]
        want = [fr for k, fr in enumerate(frames) if (pat >> k) & 1]
        n["swings"] += 1
        if loss != want: bad["APPLIED"] += 1; lines.append(f"APPLIED {key}: game life losses {loss}, pattern says {want}")
    print(f"swings {n['swings']} rolls {n['rolls']} (no d2d line {n['no_d2d']}); differing: ROLL {bad['ROLL']} APPLIED {bad['APPLIED']}")
    if len(sys.argv) > 3: open(sys.argv[3], "w").write("\n".join(lines) + "\n")
    else: print("\n".join(lines[:12]))
main()
