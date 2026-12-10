#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp66: where a teleport pad puts the hero. game.exe's FUN_00581b50 asks FUN_0064e7b0(room, twin pad's subtile, size 3, mask 0x1c09, flag 0)
(0x581b63 .. 0x581b71) for the spot; d2d's pad code (components/game/world/objects.cpp) asks Level::nearest_free(twin x, y).
Copy next to sk_tele_spot.py and drlg.py in a checkout of upstream tools/emu and run there:
    d66_padspot.py FIRST LAST OUT
For each map seed (game.exe's own level 74, collision of every room) and each pad (objects 192, 304, 305, 306) its twin (the other pad of the
same class in the same room), a 200 x 200 window of the real collision words around the twin (cells outside any room blocked, 0x1), then:
 game  = FUN_0064e7b0 run natively by sk_tele_spot.WarpOracle with size 3, flag 0 (the spot it writes back)
 d2d_nf = Level::nearest_free transcribed (ring scan of the plus footprint, mask 0x0c09; TRANSCRIBED, not run: tag I)
Line: seed S pad CLASS (x,y) twin (x,y) game (x,y) d2d_nf (x,y) dgame DIST dnf DIST same 0|1 (DIST = Chebyshev subtiles from the twin)."""
import re
import sys

import drlg
import sk_tele_spot as sk

PAD = {192, 304, 305, 306}
SIDE = sk.SIDE            # 200
MID = SIDE // 2


def nearest_free_nf(word, cx, cy, mask=0x0c09 & 0x0fff):
    def blocked(x, y):
        return word(x, y) & mask != 0

    def unit_blocked(x, y):
        return blocked(x, y) or blocked(x - 1, y) or blocked(x + 1, y) or blocked(x, y - 1) or blocked(x, y + 1)
    if not unit_blocked(cx, cy):
        return cx, cy
    for ring in range(1, 200):
        for i in range(-ring, ring + 1):
            for ox, oy in ((i, -ring), (i, ring), (-ring, i), (ring, i)):
                if not unit_blocked(cx + ox, cy + oy):
                    return cx + ox, cy + oy
    return cx, cy


def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    e = drlg.boot()
    oracle = sk.WarpOracle()
    f = open(out, "w")
    for seed in range(first, last + 1):
        if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
            e = drlg.boot(fresh=True)
        drlg.level_dump(e, seed, 74)
        lvl = drlg._last_level
        rooms = drlg.bring_up(e, lvl, seed, "shuffle")
        x0, y0 = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
        grid = {}
        for r in rooms:
            c = e.r32(e.r32(r + 0x30) + 0x20)
            w, h = e.s32(c + 8), e.s32(c + 12)
            ox, oy = (e.s32(r + 0x34) - x0) * 5, (e.s32(r + 0x38) - y0) * 5
            for y in range(h):
                for x in range(w):
                    grid[(ox + x, oy + y)] = e.r16(c + 0x24 + 2 * (y * w + x))
        units = []
        for l in drlg.units_dump(e, lvl).splitlines():
            a, b = l.split(": ", 1)
            rx, ry = (int(v) * 5 for v in a.split()[1].split(","))
            for t, i, ux, uy in re.findall(r"(\d+):(\d+) m\d+ (\d+),(\d+)", b):
                units.append(((rx, ry), int(t), int(i), rx + int(ux), ry + int(uy)))
        pads = [u for u in units if u[1] == 2 and u[2] in PAD]
        for u in pads:
            tw = [v for v in pads if v is not u and v[0] == u[0] and v[2] == u[2]]
            if not tw:
                continue
            tx, ty = tw[0][3], tw[0][4]
            dx, dy = tx - MID, ty - MID

            def word(x, y):
                return grid.get((x + dx, y + dy), 1)
            words = {}
            for y in range(SIDE):
                for x in range(SIDE):
                    v = word(x, y)
                    if v:
                        words[(x, y)] = v
            oracle.load(words)
            ev = oracle.e
            ev.w32(oracle.xy_buf, MID)
            ev.w32(oracle.xy_buf + 4, MID)
            room = ev.call(0x64e7b0, oracle.here, oracle.xy_buf, 3, sk.MASK, 0) & 0xFFFFFFFF
            gx, gy = (ev.s32(oracle.xy_buf), ev.s32(oracle.xy_buf + 4)) if room else (None, None)
            nx, ny = nearest_free_nf(word, MID, MID)
            dg = max(abs(gx - MID), abs(gy - MID)) if room else -1
            dn = max(abs(nx - MID), abs(ny - MID))
            same = int(room != 0 and (gx, gy) == (nx, ny))
            f.write(f"seed {seed} pad {u[2]} ({u[3]},{u[4]}) twin ({tx},{ty}) game {(gx + dx, gy + dy) if room else None} d2d_nf {(nx + dx, ny + dy)} dgame {dg} dnf {dn} same {same}\n")
            f.flush()
    f.close()


main()
