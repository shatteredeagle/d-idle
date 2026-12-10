#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp68: static-collision reach on game.exe's own Act 3 levels (Travincal 83, Durance 100/101/102), per map seed.
Copy next to drlg.py in a checkout of upstream tools/emu (d68_run.sh does) and run there:
    d68_reach.py FIRST LAST OUT LEVEL...
Collision is the room grids after every room is up (collision_dump's oracle); walkable = no 0x1 and no 0x8 bit; no objects, doors or
monsters (the grids hold none). Per level a line `seed S level L` then
 - 100/101: the tile units (type 5): the up tile (LvlWarp 65 or 66) and the down tile (67 or 68): islands (8-connected) and the cell steps
   from the up tile to the down tile (-1 = no path);
 - 83: waypoint 237 to the Compelling Orb 404, the Durance tile 64 and the stairs object 386;
 - 102: the arrival tile to Mephisto (monster 242), the hellgate 342, the bridge object 341 and the Mephisto spirit 401s.
Cell: the walkable cell nearest the unit within 12 subtiles."""
import os
import re
import sys
from collections import deque

import drlg

W = H = 1100


def cells(e, lvl, rooms):
    x0, y0 = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
    g = bytearray(W * H)
    for r in rooms:
        c = e.r32(e.r32(r + 0x30) + 0x20)
        w, h = e.s32(c + 8), e.s32(c + 12)
        ox, oy = (e.s32(r + 0x34) - x0) * 5, (e.s32(r + 0x38) - y0) * 5
        for y in range(h):
            for x in range(w):
                v = e.r16(c + 0x24 + 2 * (y * w + x))
                if not (v & 0x9) and 0 <= ox + x < W and 0 <= oy + y < H:
                    g[(oy + y) * W + ox + x] = 1
    return g


def nearest(g, x, y, lim=12):
    best = None
    for dy in range(-lim, lim + 1):
        for dx in range(-lim, lim + 1):
            nx, ny = x + dx, y + dy
            if 0 <= nx < W and 0 <= ny < H and g[ny * W + nx]:
                d = dx * dx + dy * dy
                if best is None or d < best[0]:
                    best = (d, ny * W + nx)
    return best[1] if best else None


def bfs(g, src):
    dist = {src: 0}
    q = deque([src])
    while q:
        p = q.popleft()
        px, py = p % W, p // W
        for dx in (-1, 0, 1):
            for dy in (-1, 0, 1):
                nx, ny = px + dx, py + dy
                if 0 <= nx < W and 0 <= ny < H:
                    t = ny * W + nx
                    if g[t] and t not in dist:
                        dist[t] = dist[p] + 1
                        q.append(t)
    return dist


def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    lids = [int(v) for v in sys.argv[4:]]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        for lid in lids:
            if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
                e = drlg.boot(fresh=True)
            drlg.level_dump(e, seed, lid)
            lvl = drlg._last_level
            rooms = drlg.bring_up(e, lvl, seed, "shuffle")
            g = cells(e, lvl, rooms)
            units = []
            for l in drlg.units_dump(e, lvl).splitlines():
                a, b = l.split(": ", 1)
                rx, ry = (int(v) * 5 for v in a.split()[1].split(","))
                for t, i, ux, uy in re.findall(r"(\d+):(\d+) m\d+ (\d+),(\d+)", b):
                    units.append((int(t), int(i), rx + int(ux), ry + int(uy)))

            def pick(t, i):
                return [u for u in units if u[0] == t and u[1] == i]

            blocked = ""
            if lid == 102 and os.environ.get("D68_STAMP") == "1":
                # the bridge object 341 (SizeX 11, SizeY 5; HasCollision0/1/3, not 2) is solid until the Guardian record's state is 2 and a player is near;
                # footprint as d2d objects.cpp:100 reads game.exe's FUN_0064d7c0: left = x - SizeX/2, top = y - SizeY/2 (integer halves)
                for u in pick(2, 341):
                    for yy in range(u[3] - 5 // 2, u[3] - 5 // 2 + 5):
                        for xx in range(u[2] - 11 // 2, u[2] - 11 // 2 + 11):
                            g[yy * W + xx] = 0
                blocked = " stamped341"

            def cell(u):
                return nearest(g, u[2], u[3])

            def steps(a, bb):
                if a is None or bb is None:
                    return -2
                return bfs(g, a).get(bb, -1)

            f.write(f"seed {seed} level {lid}")
            if lid in (100, 101):
                tiles = [u for u in units if u[0] == 5]
                up = [u for u in tiles if u[1] in (65, 66)]
                dn = [u for u in tiles if u[1] in (67, 68)]
                f.write(f" up {[(u[1], u[2], u[3]) for u in up]} down {[(u[1], u[2], u[3]) for u in dn]}")
                if up and dn:
                    f.write(f" steps_up_to_down {steps(cell(up[0]), cell(dn[0]))}")
            elif lid == 83:
                wp, orb, til, st = pick(2, 237), pick(2, 404), pick(5, 64), pick(2, 386)
                f.write(f" wp {wp} orb {orb} tile64 {til} stairs386 {st}")
                for name, tgt in (("orb", orb), ("tile64", til), ("stairs386", st)):
                    if wp and tgt:
                        f.write(f" wp_to_{name} {steps(cell(wp[0]), cell(tgt[0]))}")
            elif lid == 102:
                arr = [u for u in units if u[0] == 5]
                f.write(f" arrival {arr}")
                for name, t, i in (("mephisto", 1, 242), ("hellgate342", 2, 342), ("bridge341", 2, 341)):
                    for u in pick(t, i):
                        if arr:
                            f.write(f" arr_to_{name}{(u[2], u[3])} {steps(cell(arr[0]), cell(u))}")
                for name, (px, py) in (("kolbot_stand", (66, 69)), ("moat_spot", (110, 94)), ("hellgate_cell", (102, 69)), ("west_stand", (26, 79)), ("east_stand", (54, 79))):
                    c = nearest(g, px, py, 14)
                    f.write(f" {name}{(px, py)}->{'none' if c is None else (c % W, c // W)} arr {steps(cell(arr[0]), c) if (arr and c is not None) else '-'} meph {steps(cell(pick(1, 242)[0]), c) if c is not None else '-'}")
                for u in pick(1, 401):
                    f.write(f" spirit401{(u[2], u[3])}->{steps(cell(arr[0]), cell(u)) if arr else '?'}")
                if pick(1, 242) and pick(2, 342):
                    f.write(f" mephisto_to_hellgate {steps(cell(pick(1, 242)[0]), cell(pick(2, 342)[0]))}")
            f.write(blocked + "\n")
            f.flush()
    f.close()

main()
