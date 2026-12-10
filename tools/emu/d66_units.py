#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp66: game.exe's own Arcane Sanctuary (level 74) generator: every room's units (the pads, the portal, the waypoint,
the Summoner's journal) per map seed, as game.exe's DRLG makes them (the same oracle diff_drlg.py uses for `units`).
Copy next to drlg.py in a checkout of upstream tools/emu (d66_run.sh does) and run there:
    d66_units.py FIRST LAST OUT            # one file OUT with a line per room: seed, room x,y, def, file, units
Output line: `seed S room X,Y def D file F | type:id mode x,y flags ...` ; rooms without units are left out."""
import sys

import drlg

def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
            e = drlg.boot(fresh=True)
        head = drlg.level_dump(e, seed, 74).splitlines()
        meta = {}
        for l in head:
            p = l.split()
            if len(p) > 10 and p[2] == "12x12":
                x, y = p[0].split(",")
                meta[(int(x), int(y))] = (p[8], p[10])    # def, file
        drlg.bring_up(e, drlg._last_level, seed, "shuffle")
        drlg.tiles_dump(e, drlg._last_level)
        for l in drlg.units_dump(e, drlg._last_level).splitlines():
            a, b = l.split(": ", 1)
            xy = tuple(int(v) for v in a.split()[1].split(","))
            d = meta.get(xy, ("?", "?"))
            f.write(f"seed {seed} room {xy[0]},{xy[1]} def {d[0]} file {d[1]} | {b}\n")
    f.close()

main()
