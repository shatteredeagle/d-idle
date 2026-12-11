#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp79: static-collision reach on game.exe's own Act 2 levels, per map seed. Copy next to drlg.py in a checkout of upstream tools/emu
(d79_run.sh does):  d79_reach.py FIRST LAST OUT LEVEL...
Per level a line `seed S level L tiles [...] objs [...] mons [...]` then, from every tile unit (type 5, LvlWarp id) and every waypoint (object 156),
the 8-connected cell steps on static collision (walkable = no 0x1 and no 0x8 bit; no objects, doors or monsters) to every other target
(`name=steps`, -1 = no path, -2 = no walkable cell within 12 subtiles). Targets: objects 149 Tainted Sun altar, 152 orifice, 354 Cube chest,
355 Sewers 3 scroll chest, 356 Staff of Kings chest, 156 waypoint, 100 lair portal; monster class 229 Radament, 75 clawviper3, 251 Tyrael."""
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
    targets = {149: "sun_altar", 152: "orifice", 354: "cube_chest", 355: "scroll_chest", 356: "shaft_chest", 156: "wp", 100: "lair_portal"}
    mtargets = {229: "radament", 75: "clawviper3", 251: "tyrael"}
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
            objs = [u for u in units if u[0] == 2 and u[1] in targets] + [(u[0], u[1] + 100000, u[2], u[3]) for u in units if u[0] == 1 and u[1] in mtargets]
            f.write(f"seed {seed} level {lid} walk {sum(g)} tiles {[(u[1], u[2], u[3]) for u in tiles]} objs {[((targets if u[1] < 100000 else mtargets)[u[1] % 100000], u[2], u[3]) for u in objs]}\n")
            srcs = tiles + [u for u in objs if u[1] == 156]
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
                    row.append(f"{(targets if o[1] < 100000 else mtargets)[o[1] % 100000]}={dist.get(co, -1) if co is not None else -2}")
                for t2 in tiles:
                    if t2 is s:
                        continue
                    ct = nearest(g, t2[2], t2[3])
                    row.append(f"tile{t2[1]}={dist.get(ct, -1) if ct is not None else -2}")
                f.write(f"  from {s[0]}:{s[1]}@{s[2]},{s[3]} " + " ".join(row) + "\n")
            f.flush()
    f.close()


main()
