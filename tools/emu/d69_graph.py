#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp69: Act 4 reachability on game.exe's own static collision, per map seed.
Copy next to drlg.py in a checkout of upstream tools/emu (d69_run.sh does) and run there:
    d69_graph.py FIRST LAST OUT            (D69_STRICT=1: a diagonal step needs both orthogonal cells walkable)
Per seed: levels 103..108 are generated and brought up as diff_drlg.py does (collision of every room, walkable = no 0x1 and no
0x8 bit), all levels share one absolute grid (a level's rooms sit at room tile x 5 + cell). Then, from the cell nearest the
Fortress waypoint (object 398), a flood fill (8-connected) tells which of these are reachable on foot:
  izual (monster 256 preset in 105), warp106 (tile unit 5:69 in 106, the way to 107), wp107 (a waypoint object in 107, found by
  class), forge (object 376 in 107), star (object 255 in 108), seals 392..396 (108).
Levels 107 and 108 are far from 103..106 in the grid (the exit of 106 is a warp, not a border), so the walk is run twice:
  A: start at the Fortress waypoint; B: start at the cell nearest the return warp of 107 (tile unit 5:70 in 107, the arrival from 106).
Line: seed S | A: izual R warp106 R | B: wp107 R forge R border108 R star R seals a b c d e (R = 1 reached) | cells steps A izual / B star."""
import os
import re
import sys
from collections import deque

import drlg

STRICT = os.environ.get("D69_STRICT") == "1"
WPCLS = {119, 145, 156, 157, 237, 238, 288, 323, 324, 398, 402, 429, 494, 496, 511, 539}


def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        grid = {}                                              # (x, y) -> 1 walkable
        units = []                                             # (level, type, id, x, y)
        for lid in (103, 104, 105, 106, 107, 108):
            if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 6 // 10:
                e = drlg.boot(fresh=True)
            drlg.level_dump(e, seed, lid)
            lvl = drlg._last_level
            rooms = drlg.bring_up(e, lvl, seed, "shuffle")
            for r in rooms:
                c = e.r32(e.r32(r + 0x30) + 0x20)
                w, h = e.s32(c + 8), e.s32(c + 12)
                ox, oy = e.s32(r + 0x34) * 5, e.s32(r + 0x38) * 5
                for y in range(h):
                    for x in range(w):
                        v = e.r16(c + 0x24 + 2 * (y * w + x))
                        if not (v & 0x9):
                            grid[(ox + x, oy + y)] = 1
                u = e.r32(r + 0x5c)
                while u:
                    units.append((lid, e.s32(u + 0x14), e.s32(u + 4), ox + e.s32(u + 8), oy + e.s32(u + 0x18)))
                    u = e.r32(u + 0xc)

        def flood(starts):
            dist = {}
            q = deque()
            for s in starts:
                dist[s] = 0
                q.append(s)
            while q:
                p = q.popleft()
                for dx in (-1, 0, 1):
                    for dy in (-1, 0, 1):
                        if not dx and not dy:
                            continue
                        t = (p[0] + dx, p[1] + dy)
                        if t in grid and t not in dist:
                            if STRICT and dx and dy and not ((p[0] + dx, p[1]) in grid and (p[0], p[1] + dy) in grid):
                                continue
                            dist[t] = dist[p] + 1
                            q.append(t)
            return dist

        def nearest(x, y, rad=40):
            best = None
            for dy in range(-rad, rad + 1):
                for dx in range(-rad, rad + 1):
                    t = (x + dx, y + dy)
                    if t in grid:
                        d = dx * dx + dy * dy
                        if best is None or d < best[0]:
                            best = (d, t)
            return best[1] if best else None

        def first_unit(lid, typ, ids):
            return next(((x, y) for l, t, i, x, y in units if l == lid and t == typ and i in ids), None)

        def reach(dist, pos, rad=6):
            if pos is None:
                return (-1, -1)
            best = None
            for dy in range(-rad, rad + 1):
                for dx in range(-rad, rad + 1):
                    t = (pos[0] + dx, pos[1] + dy)
                    if t in dist and (best is None or dist[t] < best):
                        best = dist[t]
            return (1, best) if best is not None else (0, -1)

        wpt = first_unit(103, 2, {398})
        sA = nearest(*wpt) if wpt else None
        dA = flood([sA]) if sA else {}
        izual = first_unit(105, 1, {256})
        warp106 = first_unit(106, 5, {69})
        ri, si = reach(dA, izual), reach(dA, warp106)
        back = first_unit(107, 5, {70})
        sB = nearest(*back) if back else None
        dB = flood([sB]) if sB else {}
        wp107 = next(((x, y) for l, t, i, x, y in units if l == 107 and t == 2 and i in WPCLS), None)
        forge = first_unit(107, 2, {376})
        star = first_unit(108, 2, {255})
        seals = [first_unit(108, 2, {c}) for c in (392, 393, 394, 395, 396)]
        # the walk from 107 into 108 is a border: any reached cell in 108's rectangle
        r108 = any(dB.get((x, y)) is not None for (x, y) in [(p[0], p[1]) for p in ([star] if star else [])])
        rw, rf, rs = reach(dB, wp107), reach(dB, forge), reach(dB, star)
        rseal = [reach(dB, s)[0] for s in seals]
        f.write(f"seed {seed} | A: izual {ri[0]} ({ri[1]}) warp106 {si[0]} ({si[1]}) | B: wp107 {rw[0]} forge {rf[0]} star {rs[0]} ({rs[1]}) seals {' '.join(map(str, rseal))} | arrival107 {back} wp107 {wp107} izual {izual}\n")
        f.flush()
    f.close()


main()
