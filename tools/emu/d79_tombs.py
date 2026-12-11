#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp79: the act's tomb roll (FUN_00642da0 run by game.exe's own act builder) per map seed: act +0x94 and +0x484, as drlg.layout_dump
prints them ("tombs A B", each a Levels.txt id 66..72). Copy next to drlg.py in a checkout of upstream tools/emu (d79_run.sh does).
    d79_tombs.py FIRST LAST OUT          # a line `seed S tombs A B`"""
import sys
import drlg

def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
            e = drlg.boot(fresh=True)
        t = [l for l in drlg.layout_dump(e, seed, 46).splitlines() if l.startswith("tombs")][0]
        f.write(f"seed {seed} {t}\n")
    f.close()

main()
