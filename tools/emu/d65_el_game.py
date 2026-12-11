#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp65: melee side part (El) of the Claw Viper, Maggot Larva, Sand Maggot, Queen rows from the REAL entry FUN_005dead0 (mode A1 = 4), per difficulty,
read back with FUN_00625480 (0x15/0x16 physical, 0x30.. elements, 0x39..0x3b poison). Run with d60_run.sh style (copy into an upstream tools/emu checkout).
    d65_el_game.py OUT"""
import sys
from mm_launch import G
ROWS = {74: "clawviper2", 75: "clawviper3", 180: "maggotbaby1", 182: "maggotbaby3", 68: "sandmaggot1", 70: "sandmaggot3", 284: "maggotqueen1"}
KEEP = [0x15, 0x16, 0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x3b, 0x3c, 0x3d, 0x3e, 0x3f, 0x40, 0x41, 0x42]


def rd(e, u):
    return " ".join(f"{s:#x}={e.call(0x625480, u, s, 0)}" for s in KEEP if e.call(0x625480, u, s, 0))


def run(out):
    f = open(out, "w")
    for cls, nm in ROWS.items():
        for diff in (0, 1, 2):
            g = G(diff)
            e = g.e
            u, x, y = g.unit(cls, 0)
            fr0 = e.r32(g.g + 0xa8)
            f.write(f"{nm}\tdiff {diff}\tfresh level {e.call(0x625480, u, 12, 0)}\t{rd(e, u)}\n")
            r = e.call(0x5dead0, 4, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
            f.write(f"{nm}\tdiff {diff}\tA1 ret {r} mode {e.r32(u + 0x10)}\t{rd(e, u)}\n")
            e.call(0x5dead0, 4, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
            f.write(f"{nm}\tdiff {diff}\tA1 twice mode {e.r32(u + 0x10)}\t{rd(e, u)}\n")
            for fr in range(1, 40):
                e.w32(g.g + 0xa8, fr0 + fr)
                e.call(0x5414d0, ecx=g.g)
            f.write(f"{nm}\tdiff {diff}\tafter 40 frames mode {e.r32(u + 0x10)}\t{rd(e, u)}\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
