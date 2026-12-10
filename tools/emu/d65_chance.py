#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp65: how often does the maggotbaby1 (class 180) A1 mode start write the poison stats (El1Pct 5 in NM and Hell, blank in Normal)?  N units per difficulty,
each through the real entry FUN_005dead0 (A1, mode 4). d65_chance.py OUT [N]"""
import sys
from mm_launch import G


def run(out, n):
    f = open(out, "w")
    for cls in (180, 182):
        for diff in (0, 1, 2):
            g = G(diff)
            e = g.e
            hit = {}
            for k in range(n):
                u, x, y = g.unit(cls, k)
                e.call(0x5dead0, 4, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
                v = tuple(e.call(0x625480, u, s, 0) for s in (0x39, 0x3a, 0x3b))
                if any(v): hit[v] = hit.get(v, 0) + 1
            f.write(f"class {cls} diff {diff} units {n} poison_written {sum(hit.values())} values(min,max,len)->count {hit}\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 200)
