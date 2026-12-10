#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: the unit's attack rating (stat 0x13) and damage (0x15 / 0x16) before each Fire Hit swing and after its mode ends."""
import sys
from mm_launch import G, rows
def s32(v): return v - (1 << 32) if v & 0x80000000 else v
def run(tables, mid, diff, n):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {x["skill"]: x for x in rows(tables, "skills.txt")}
    sid = int(sk[mons[mid]["Skill1"]]["Id"]); mode = 14 if mons[mid]["Sk1mode"].startswith("seq_") else {"A1": 4, "A2": 5, "S1": 8}[mons[mid]["Sk1mode"]]
    g = G(diff); e = g.e
    e.hook(0x554200, lambda e: 1, 1)
    u, x, y = g.unit(int(mons[mid]["hcIdx"]), 0)
    r_, x_, y_ = g.spot(0)
    t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons["zombie1"]["hcIdx"]))
    st = lambda k: s32(e.call(0x625480, u, k, 0))
    print("spawn", st(0x13), st(0x15), st(0x16))
    for k in range(n):
        e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 30)
        fr0 = e.r32(g.g + 0xa8)
        a0 = (st(0x13), st(0x15), st(0x16))
        e.call(0x5dead0, mode, sid, t, 0, 0, ecx=g.g, edx=u)
        a1 = (st(0x13), st(0x15), st(0x16))
        row = []
        for fr in range(1, 25):
            e.w32(g.g + 0xa8, fr0 + fr); e.call(0x5414d0, ecx=g.g)
            row.append((fr, e.r32(u + 0x10), st(0x13)))
        print("swing", k, "before", a0, "after start", a1, "mode/AR by frame", [(f, m, a) for f, m, a in row if f in (1, 5, 6, 7, 8, 12, 14, 16, 24)])
run(sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]))
