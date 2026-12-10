#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: does the mode overlay stack? Andariel (class 156): A1 started through the real entry (FUN_005dead0), the El / damage stats read; A1 started AGAIN
while in A1 (FUN_005a68e0 leaves the old mode first); then the mode run to its end (FUN_005414d0 per frame) and the stats read in NU.  d60_el_twice.py OUT"""
import sys
from mm_launch import G

KEEP = [0x15, 0x16, 0x39, 0x3a, 0x3b]


def rd(e, u):
    return " ".join(f"{s:#x}={e.call(0x625480, u, s, 0)}" for s in KEEP)


def run(out):
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        u, x, y = g.unit(156, 0)
        fr0 = e.r32(g.g + 0xa8)
        f.write(f"diff {diff} fresh {rd(e, u)}\n")
        e.call(0x5dead0, 4, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
        f.write(f"diff {diff} A1 once  mode {e.r32(u + 0x10)} {rd(e, u)}\n")
        e.call(0x5dead0, 4, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
        f.write(f"diff {diff} A1 twice mode {e.r32(u + 0x10)} {rd(e, u)}\n")
        for fr in range(1, 40):
            e.w32(g.g + 0xa8, fr0 + fr)
            e.call(0x5414d0, ecx=g.g)
        f.write(f"diff {diff} after 40 frames mode {e.r32(u + 0x10)} {rd(e, u)}\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
