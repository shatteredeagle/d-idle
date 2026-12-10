#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: the Summoner as game.exe spawns him (FUN_00555230): level, life, defence, resists, speed. No writes.  d60_sum_life.py OUT"""
import sys
from mm_launch import G

ST = {"level": 12, "maxhp": 7, "hp": 6, "def": 31, "fire": 39, "ltng": 41, "cold": 43, "pois": 45, "magic": 37, "tohit": 19, "velpct": 67, "mindmg": 21, "maxdmg": 22}


def run(out):
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        u, x, y = g.unit(250, 0)
        v = {k: e.call(0x625480, u, s, 0) for k, s in ST.items()}
        v = {k: (n - (1 << 32) if n & 0x80000000 else n) for k, n in v.items()}
        v["maxhp"] //= 256
        v["hp"] //= 256
        f.write(f"diff {diff} " + " ".join(f"{k}={n}" for k, n in v.items()) + "\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
