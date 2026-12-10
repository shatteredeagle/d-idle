#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp64: Duriel's swing stats as game.exe sets them for each attack mode: FUN_005a4f50(unit, mode) (the stat overlay a swing runs) on a Duriel made by
FUN_00555230 in a Lord of Destruction game (byte +0x6a = 1, monster-stats-trace Q2). Reads stats 0x13 to-hit, 0x15 / 0x16 damage, 0x42 stun (El1) after
modes A1 (4), A2 (5), S1 (8). No writes beyond the engine's own.  d64_swing_game.py OUT"""
import sys

import monsters
from mm_launch import G

_ng = monsters.new_game


def ng(e, seed, difficulty=0):
    g = _ng(e, seed, difficulty)
    e.mu.mem_write(g + 0x6a, bytes([1]))
    return g


monsters.new_game = ng


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(out):
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        u, x, y = g.unit(211, 0)
        for name, mode in (("A1", 4), ("A2", 5), ("S1", 8)):
            e.call(0x5a4f50, ecx=u, edx=mode)
            v = {k: s32(e.call(0x625480, u, s, 0)) for k, s in (("tohit", 0x13), ("min", 0x15), ("max", 0x16), ("stun", 0x42), ("level", 12))}
            f.write(f"diff {diff} {name} " + " ".join(f"{k}={n}" for k, n in v.items()) + "\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
