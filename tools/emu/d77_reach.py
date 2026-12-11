#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp77: static-collision reach on game.exe's own Act 3 levels (Travincal 83, Durance 100/101/102), per map seed.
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
    targets = {193: "lamtome", 251: "gidbinn_stand", 252: "gidbinn_altar", 366: "sewer_stairs", 367: "sewer_lever",
               405: "chest405_heart", 406: "chest406_brain", 407: "chest407_eye", 237: "wp"}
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
            tiles = [u for u in units if u[0] == 5]
            objs = [u for u in units if u[0] == 2 and u[1] in targets]
            f.write(f"seed {seed} level {lid} tiles {[(u[1], u[2], u[3]) for u in tiles]} objs {[(targets[u[1]], u[2], u[3]) for u in objs]}\n")
            srcs = tiles + [u for u in objs if u[1] == 237]
            for s in srcs:
                cs = nearest(g, s[2], s[3])
                if cs is None:
                    f.write(f"  from {s[0]}:{s[1]}@{s[2]},{s[3]} no walkable cell\n")
                    continue
                dist = bfs(g, cs)
                row = []
                for o in objs:
                    if o is s:
                        continue
                    co = nearest(g, o[2], o[3])
                    row.append(f"{targets[o[1]]}={dist.get(co, -1) if co is not None else -2}")
                for t2 in tiles:
                    if t2 is s:
                        continue
                    ct = nearest(g, t2[2], t2[3])
                    row.append(f"tile{t2[1]}={dist.get(ct, -1) if ct is not None else -2}")
                f.write(f"  from {s[0]}:{s[1]}@{s[2]},{s[3]} " + " ".join(row) + "\n")
            f.flush()
    f.close()


main()
