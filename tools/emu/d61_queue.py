#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: the attacker's queue of pending hit records (unit +0xac, next at node +0x84, FUN_0057ca80 appends, FUN_0057d4f0 applies the first match,
FUN_0057c9f0 deletes every match): its length and the target's life after each frame of consecutive Fire Hit swings.
    d61_run.sh d61_queue.py TABLES_DIR MONSTER_ID SWINGS [DIFF]"""
import sys
from mm_launch import G, rows
def s32(v): return v - (1 << 32) if v & 0x80000000 else v
def qlen(e, u):
    n, p = 0, e.r32(u + 0xac)
    while p and n < 50: n += 1; p = e.r32(p + 0x84)
    return n
def run(tables, mid, n, diff=0):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    m = mons[mid]; sid = int(sk[m["Skill1"]]["Id"])
    g = G(diff); e = g.e
    e.hook(0x554200, lambda e: 1, 1); e.hook(0x57ec10, lambda e: 1, 3)
    u, x, y = g.unit(int(m["hcIdx"]), 0)
    r_, x_, y_ = g.spot(0)
    t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons["zombie1"]["hcIdx"]))
    e.call(0x627260, t, 7, 0x7ffff00, 0); e.call(0x627260, t, 6, 0x3000000, 0)
    for k in range(n):
        e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 30); fr0 = e.r32(g.g + 0xa8)
        row = [("start", qlen(e, u), None)]
        e.call(0x5dead0, 14, sid, t, 0, 0, ecx=g.g, edx=u)
        row = [("after start", qlen(e, u), s32(e.call(0x625480, t, 6, 0)))]
        for fr in range(1, 17):
            e.w32(g.g + 0xa8, fr0 + fr); e.call(0x5414d0, ecx=g.g)
            if fr in (5, 6, 7, 8, 12, 16): row.append((f"f{fr}", qlen(e, u), s32(e.call(0x625480, t, 6, 0))))
        print("swing", k, "queue length / target life:", row)
run(sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]) if len(sys.argv) > 4 else 0)
