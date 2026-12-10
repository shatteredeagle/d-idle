#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp69: do the bot's hard-coded Chaos Sanctuary node paths (internal/boss/seals.go, from Kolbot) fit game.exe's own level 108?
Copy next to drlg.py in a checkout of upstream tools/emu (d69_run.sh does) and run there; SEALS_GO names seals.go:
    SEALS_GO=internal/boss/seals.go d69_paths.py FIRST LAST OUT
Per seed: collision of level 108 (rooms brought up as diff_drlg.py does; walkable = no 0x1 and no 0x8 bit), the seal objects and
the layout letters the bot's probes read (396 y==5275, 394 x==7773, 392 x==7893 -> A). Then for the entrance-to-star path and each
group's path (A or B as detected): every node's nearest walkable cell (distance), whether consecutive nodes lie in one connected
region (8-connected flood fill), and the distance from the path's last node and from every node to each seal of the group.
Line: seed S layouts viz/seis/inf | path NAME: nodes N blocked(>3 off) b disconnected d | seal C at (x,y) nearest node D reachable-from-star R."""
import os
import re
import sys
from collections import deque

import drlg

SRC = open(os.environ["SEALS_GO"]).read()


def nodes(name):
    m = re.search(name + r"\s*=\s*pts\(([^)]*)\)", SRC) or re.search(r"\b" + name + r":\s*pts\(([^)]*)\)", SRC)
    v = [int(x) for x in re.findall(r"\d+", m.group(1))]
    return list(zip(v[0::2], v[1::2]))


def group_paths():
    out = {}
    for g in re.finditer(r'\{Name: "(\w+)".*?A:\s*pts\(([^)]*)\),\s*B:\s*pts\(([^)]*)\)\}', SRC, re.S):
        a = [int(x) for x in re.findall(r"\d+", g.group(2))]
        b = [int(x) for x in re.findall(r"\d+", g.group(3))]
        out[g.group(1)] = (list(zip(a[0::2], a[1::2])), list(zip(b[0::2], b[1::2])))
    return out


def main():
    first, last, outp = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    ent = nodes("EntranceToStar")
    gp = group_paths()
    e = drlg.boot()
    f = open(outp, "w")
    for seed in range(first, last + 1):
        if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 6 // 10:
            e = drlg.boot(fresh=True)
        drlg.level_dump(e, seed, 108)
        lvl = drlg._last_level
        rooms = drlg.bring_up(e, lvl, seed, "shuffle")
        grid = set()
        seals = {}
        for r in rooms:
            c = e.r32(e.r32(r + 0x30) + 0x20)
            w, h = e.s32(c + 8), e.s32(c + 12)
            ox, oy = e.s32(r + 0x34) * 5, e.s32(r + 0x38) * 5
            for y in range(h):
                for x in range(w):
                    if not (e.r16(c + 0x24 + 2 * (y * w + x)) & 0x9):
                        grid.add((ox + x, oy + y))
            u = e.r32(r + 0x5c)
            while u:
                if e.s32(u + 0x14) == 2 and e.s32(u + 4) in (392, 393, 394, 395, 396):
                    seals[e.s32(u + 4)] = (ox + e.s32(u + 8), oy + e.s32(u + 0x18))
                u = e.r32(u + 0xc)
        comp = {}
        n = 0
        for s in grid:
            if s in comp:
                continue
            n += 1
            comp[s] = n
            q = deque([s])
            while q:
                p = q.popleft()
                for dx in (-1, 0, 1):
                    for dy in (-1, 0, 1):
                        t = (p[0] + dx, p[1] + dy)
                        if t in grid and t not in comp:
                            comp[t] = n
                            q.append(t)

        def snap(x, y, rad=12):
            best = None
            for dy in range(-rad, rad + 1):
                for dx in range(-rad, rad + 1):
                    t = (x + dx, y + dy)
                    if t in grid:
                        d = max(abs(dx), abs(dy))
                        if best is None or d < best[0]:
                            best = (d, t)
            return best or (99, None)

        a_v = seals[396][1] == 5275
        a_s = seals[394][0] == 7773
        a_i = seals[392][0] == 7893
        letters = {"vizier": a_v, "seis": a_s, "infector": a_i}
        star_c = snap(7791, 5293)[1]
        line = [f"seed {seed} layouts viz {'A' if a_v else 'B'} seis {'A' if a_s else 'B'} inf {'A' if a_i else 'B'} starcomp {comp.get(star_c)}"]

        def check(name, path):
            bad = 0
            dis = 0
            far = 0
            prev = None
            for (x, y) in path:
                d, t = snap(x, y)
                if t is None or d > 3:
                    bad += 1
                if t is not None:
                    far = max(far, d)
                    if prev is not None and comp[t] != comp[prev]:
                        dis += 1
                    prev = t
            line.append(f"path {name}: nodes {len(path)} off>3 {bad} maxoff {far} disconnected {dis}")

        check("entrance", ent)
        for name, (pa, pb) in gp.items():
            check(name + ("A" if letters[name] else "B"), pa if letters[name] else pb)
            cls = {"vizier": (395, 396), "seis": (394,), "infector": (392, 393)}[name]
            path = pa if letters[name] else pb
            for c in cls:
                sx, sy = seals[c]
                dn = min(max(abs(x - sx), abs(y - sy)) for x, y in path)
                last_d = max(abs(path[-1][0] - sx), abs(path[-1][1] - sy))
                st = snap(sx, sy, 6)[1]
                line.append(f"seal {c} ({sx},{sy}) nearest-node {dn} last-node {last_d} same-region-as-star {int(st is not None and comp[st] == comp.get(star_c))}")
        f.write(" | ".join(line) + "\n")
        f.flush()
    f.close()


main()
