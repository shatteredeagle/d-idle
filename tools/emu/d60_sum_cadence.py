#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: the Summoner's cast cadence in game.exe: FUN_005dead0 (the think's own call) then FUN_005414d0 per frame; prints the frames at which
the unit's mode (+0x10) changes, the frame the missiles are made (FUN_0059fa30 hook) and the pending events of types 0..2 / the think type.
    d60_sum_cadence.py OUT"""
import sys

from unicorn import UC_HOOK_CODE
from mm_launch import G

SC = 7
NAMES = {0: "DT", 1: "NU", 2: "WL", 3: "GH", 4: "A1", 5: "A2", 6: "BL", 7: "SC", 8: "S1", 9: "S2", 10: "S3", 11: "S4", 12: "DD", 13: "KB", 14: "SQ", 15: "RN"}


def run(out):
    f = open(out, "w")
    for diff in (0, 1, 2):
        for sid in (55, 44, 47):
            g = G(diff)
            e = g.e
            u, x, y = g.unit(250, 0)
            fr0 = e.r32(g.g + 0xa8)
            made = []
            cur = [0]
            hk = e.mu.hook_add(UC_HOOK_CODE, lambda mu, a, s, _: made.append(cur[0]), begin=0x59fa30, end=0x59fa30)
            e.call(0x5dead0, SC, sid, 0, x + 5, y + 5, ecx=g.g, edx=u)
            last = e.r32(u + 0x10)
            marks = []
            for fr in range(1, 80):
                cur[0] = fr
                e.w32(g.g + 0xa8, fr0 + fr)
                e.call(0x5414d0, ecx=g.g)
                m = e.r32(u + 0x10)
                if m != last:
                    marks.append(f"+{fr}:{NAMES.get(m, m)}")
                    last = m
            ev = [e.call(0x5415a0, t, ecx=g.g, edx=u) - fr0 for t in range(8)]
            f.write(f"diff {diff} skill {sid} missiles_made_at {sorted(set(made))} mode_changes {' '.join(marks)} pending_events_after_80 {ev}\n")
            e.mu.hook_del(hk)
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
