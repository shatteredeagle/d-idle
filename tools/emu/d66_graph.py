#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp66: is the Summoner reachable on foot, with the bot's pad class only, or with every pad class? From game.exe's own generator.
Copy next to drlg.py in a checkout of upstream tools/emu (d66_run.sh does) and run there:
    d66_graph.py FIRST LAST OUT
Per map seed (game.exe's DRLG, level 74, rooms brought up as diff_drlg.py does): the collision grid of every room (the oracle of
collision_dump, walkable = no 0x1 and no 0x8 bit), the units of every room (units_dump), then
 - flood-fill the walkable cells (8-connected) into islands,
 - the arrival island: the walkable cells within 8 subtiles of the portal object 298 (the bot's lab arrival is 1 to 2 subtiles from it),
 - each pad (objects 192, 304, 305, 306, OperateFn 27) pairs with the other pad of ITS OWN CLASS in the SAME ROOM (game.exe FUN_00581bf0: the room's
   unit list, type 2, same class, not itself); it lands on the walkable cell nearest the twin; a pad is used from the islands within 4 subtiles of it,
 - breadth-first over islands, with pad class sets (192 only | all), and the target = the Summoner (monster 250) and his journal (357): islands within 6 subtiles.
Line: seed S summoner_room X,Y arrival_isl N | walk R | pad192 R hops H | allpads R hops H | pads 192:a 304:b 305:c 306:d (R = 1 reached, 0 not)."""
import os
import re
import sys
from collections import deque

import drlg

PAD = {192, 304, 305, 306}
STRICT = os.environ.get("D66_STRICT") == "1"     # 1: a diagonal step needs both orthogonal cells walkable (no corner squeeze); default 8-connected


def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
            e = drlg.boot(fresh=True)
        drlg.level_dump(e, seed, 74)
        lvl = drlg._last_level
        rooms = drlg.bring_up(e, lvl, seed, "shuffle")
        x0, y0 = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
        W = H = 1000
        g = bytearray(W * H)                                   # 1 = walkable
        for r in rooms:
            c = e.r32(e.r32(r + 0x30) + 0x20)
            w, h = e.s32(c + 8), e.s32(c + 12)
            ox, oy = (e.s32(r + 0x34) - x0) * 5, (e.s32(r + 0x38) - y0) * 5
            for y in range(h):
                for x in range(w):
                    v = e.r16(c + 0x24 + 2 * (y * w + x))
                    if not (v & 0x9) and 0 <= ox + x < W and 0 <= oy + y < H:
                        g[(oy + y) * W + ox + x] = 1
        isl = [0] * (W * H)
        n = 0
        for s in range(W * H):
            if g[s] and not isl[s]:
                n += 1
                isl[s] = n
                q = deque([s])
                while q:
                    p = q.popleft()
                    px, py = p % W, p // W
                    for dx in (-1, 0, 1):
                        for dy in (-1, 0, 1):
                            nx, ny = px + dx, py + dy
                            if 0 <= nx < W and 0 <= ny < H:
                                t = ny * W + nx
                                if STRICT and dx and dy and not (g[py * W + nx] and g[ny * W + px]):
                                    continue
                                if g[t] and not isl[t]:
                                    isl[t] = n
                                    q.append(t)

        def near(x, y, rad):
            s = set()
            for dy in range(-rad, rad + 1):
                for dx in range(-rad, rad + 1):
                    nx, ny = x + dx, y + dy
                    if 0 <= nx < W and 0 <= ny < H and isl[ny * W + nx]:
                        s.add(isl[ny * W + nx])
            return s

        def nearest(x, y):
            for rad in range(1, 30):
                s = near(x, y, rad)
                if s:
                    best = None
                    for dy in range(-rad, rad + 1):
                        for dx in range(-rad, rad + 1):
                            nx, ny = x + dx, y + dy
                            if 0 <= nx < W and 0 <= ny < H and isl[ny * W + nx]:
                                d = dx * dx + dy * dy
                                if best is None or d < best[0]:
                                    best = (d, isl[ny * W + nx])
                    return best[1]
            return 0

        units = []                                              # (room ox,oy, type, id, x, y)
        for l in drlg.units_dump(e, lvl).splitlines():
            a, b = l.split(": ", 1)
            rx, ry = (int(v) * 5 for v in a.split()[1].split(","))
            for t, i, ux, uy in re.findall(r"(\d+):(\d+) m\d+ (\d+),(\d+)", b):
                units.append(((rx, ry), int(t), int(i), rx + int(ux), ry + int(uy)))
        arrival = [u for u in units if u[1] == 2 and u[2] == 298][0]
        start = near(arrival[3], arrival[4], 8)
        summ = [u for u in units if u[1] == 1 and u[2] == 250][0]
        jour = [u for u in units if u[1] == 2 and u[2] == 357][0]
        targets = near(summ[3], summ[4], 6) | near(jour[3], jour[4], 6)
        edges = {192: [], 0: []}                                  # island pairs (a, b); 0 = every class
        counts = {k: 0 for k in sorted(PAD)}
        pads = [u for u in units if u[1] == 2 and u[2] in PAD]
        for u in pads:
            counts[u[2]] += 1
            twins = [v for v in pads if v is not u and v[0] == u[0] and v[2] == u[2]]
            if not twins:
                continue
            land = nearest(twins[0][3], twins[0][4])
            for a in near(u[3], u[4], 4):
                if land:
                    edges[0].append((a, land))
                    if u[2] == 192:
                        edges[192].append((a, land))

        def bfs(kind):
            adj = {}
            for a, b in edges.get(kind, []):
                adj.setdefault(a, set()).add(b)
            dist = {i: 0 for i in start}
            q = deque(start)
            while q:
                p = q.popleft()
                for t in adj.get(p, ()):
                    if t not in dist:
                        dist[t] = dist[p] + 1
                        q.append(t)
            hit = [dist[t] for t in targets if t in dist]
            return (1, min(hit)) if hit else (0, -1)

        walk = 1 if any(t in start for t in targets) else 0
        # cell steps (8-connected, a diagonal is one step) from the cell nearest the portal to the cell nearest the Summoner, walking only
        steps = -1
        if walk:
            def cell(x, y):
                for rad in range(0, 30):
                    for dy in range(-rad, rad + 1):
                        for dx in range(-rad, rad + 1):
                            if max(abs(dx), abs(dy)) == rad and 0 <= x + dx < W and 0 <= y + dy < H and isl[(y + dy) * W + x + dx]:
                                return (y + dy) * W + x + dx
                return -1
            a0, b0 = cell(arrival[3], arrival[4] + 1), cell(summ[3], summ[4])
            dist = {a0: 0}
            q = deque([a0])
            while q and b0 not in dist:
                p0 = q.popleft()
                px, py = p0 % W, p0 // W
                for dx in (-1, 0, 1):
                    for dy in (-1, 0, 1):
                        nx, ny = px + dx, py + dy
                        if 0 <= nx < W and 0 <= ny < H:
                            t = ny * W + nx
                            if STRICT and dx and dy and not (g[py * W + nx] and g[ny * W + px]):
                                continue
                            if g[t] and t not in dist:
                                dist[t] = dist[p0] + 1
                                q.append(t)
            steps = dist.get(b0, -1)
        r192, h192 = bfs(192)
        rall, hall = bfs(0)
        sr = f"{summ[0][0] // 5},{summ[0][1] // 5}"
        f.write(f"seed {seed} summoner_room {sr} islands {n} arrival_isl {sorted(start)} | walk {walk} steps {steps} | pad192 {r192} hops {h192} | allpads {rall} hops {hall} | pads "
                + " ".join(f"{k}:{v}" for k, v in counts.items()) + "\n")
        f.flush()
    f.close()


main()
