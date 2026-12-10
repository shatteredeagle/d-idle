#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: audit of decomp57's oracle. decomp57 (and its fork tool mode_rates.py) ran FUN_00623f50 from its entry with HOOKED inputs (the stat getters, the
mode record with the case's AnimData speed, the current skill). This script runs the REAL entry on a REAL Andariel: FUN_005dead0 (the call the think makes) ->
FUN_005a7c20 -> the rate FUN_00623f50 with the unit's own stats and tables; the stats of the case are set first on the real unit (mm_diff.setstat), the rate is
read from the unit (+0x4c, signed word). Cases: the lines of decomp57-andy-modes-game.txt (`class mode skill speed vel frw fhr fbr held ias r68 r69 flags | rate`);
the oracle value there is the right-hand number.
    d60_rate_chain.py CASES_FILE OUT"""
import sys

from mm_diff import setstat
from mm_launch import G


def s16(v): return (v & 0xffff) - ((v & 0x8000) << 1)


def run(cases, out):
    lines = [l for l in open(cases) if "|" in l]
    f = open(out, "w")
    g = None
    for n, l in enumerate(lines):
        left, right = l.split("|")
        c = [int(x) for x in left.split()]
        cls, mode, skill, speed, vel, frw, fhr, fbr, held, ias, r68, r69, flags = c
        want = int(right)
        g = G(0)                      # a fresh game per case would be slow: one per difficulty is enough, a fresh unit per case
        e = g.e
        u, x, y = g.unit(cls, n)
        for stat, v in ((0x43, vel), (68, r68), (69, r69), (99, fhr), (93, ias), (96, frw), (102, fbr)):
            if v:                 # a zero stat is not inserted (an entry of 0 trips game.exe's StatsEx assert); the getter returns 0 for a missing one
                setstat(e, u, stat, v)
        e.call(0x5dead0, mode, skill, 0, x + 5, y + 5, ecx=g.g, edx=u)
        got = s16(e.r32(u + 0x4c))
        f.write(f"{l.split('|')[0].strip()} | want {want} chain {got} mode_now {e.r32(u + 0x10)}\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], sys.argv[2])
