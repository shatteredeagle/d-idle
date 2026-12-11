#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp68: game.exe's own level generator for Act 3 levels: every room's units per map seed, as game.exe's DRLG makes
them (the oracle diff_drlg.py uses for `units`). Copy next to drlg.py in a checkout of upstream tools/emu (d68_run.sh does):
    d68_units.py FIRST LAST OUT LEVEL...       # OUT gets a line per room: seed, level, room x,y, def, file, units
Line: `seed S level L room X,Y def D file F | type:id mode x,y flags ...` (rooms without units left out)."""
import sys

import drlg

def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    lids = [int(v) for v in sys.argv[4:]]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        for lid in lids:
            if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
                e = drlg.boot(fresh=True)
            head = drlg.level_dump(e, seed, lid).splitlines()
            f.write(f"seed {seed} level {lid} {head[0]}\n")
            meta = {}
            for l in head:
                p = l.split()
                if len(p) > 10 and p[2] in ("12x12",):
                    x, y = p[0].split(",")
                    meta[(int(x), int(y))] = (p[8], p[10])
            drlg.bring_up(e, drlg._last_level, seed, "shuffle")
            drlg.tiles_dump(e, drlg._last_level)
            for l in drlg.units_dump(e, drlg._last_level).splitlines():
                a, b = l.split(": ", 1)
                xy = tuple(int(v) for v in a.split()[1].split(","))
                d = meta.get(xy, ("?", "?"))
                f.write(f"seed {seed} level {lid} room {xy[0]},{xy[1]} def {d[0]} file {d[1]} | {b}\n")
            f.flush()
    f.close()

main()
