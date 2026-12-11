#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp69: game.exe's own Act 4 generator (levels 103 to 108) per map seed: level rectangle, every room (def, file),
and every room's units in ABSOLUTE subtiles (room tile x * 5 + room-relative subtile), as game.exe's DRLG makes them.
Copy next to drlg.py in a checkout of upstream tools/emu (d66_run.sh does that for any script) and run there:
    d69_units.py FIRST LAST OUT [LEVELS]      # LEVELS default 103,104,105,106,107,108
Output lines: `seed S level L at X,Y size WxH`, `seed S level L room RX,RY def D file F`,
`seed S level L unit T:ID mode M abs AX,AY rel RX,RY flags F`  (T 1 monster, 2 object, 5 tile/warp)."""
import sys

import drlg

def main():
    first, last, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
    lids = [int(v) for v in sys.argv[4].split(",")] if len(sys.argv) > 4 else [103, 104, 105, 106, 107, 108]
    e = drlg.boot()
    f = open(out, "w")
    for seed in range(first, last + 1):
        for lid in lids:
            if e.brk - drlg.emu.HEAP > drlg.emu.HEAP_SIZE * 7 // 10:
                e = drlg.boot(fresh=True)
            head = drlg.level_dump(e, seed, lid).splitlines()
            lvl = drlg._last_level
            x0, y0 = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
            f.write(f"seed {seed} level {lid} at {x0},{y0} size {e.s32(lvl+0x24)}x{e.s32(lvl+0x28)}\n")
            for l in head:
                p = l.split()
                if "def" in p:
                    f.write(f"seed {seed} level {lid} room {p[0]} def {p[p.index('def')+1]} file {p[p.index('file')+1]}\n")
                elif p[0] == "flags":
                    f.write(f"seed {seed} level {lid} flags {p[1]}\n")
            rooms = drlg.bring_up(e, lvl, seed, "shuffle")
            drlg.tiles_dump(e, lvl)
            for r in rooms:
                rx, ry = e.s32(r + 0x34), e.s32(r + 0x38)
                u = e.r32(r + 0x5c)
                while u:
                    t, i, m = e.s32(u + 0x14), e.s32(u + 4), e.s32(u)
                    ux, uy = e.s32(u + 8), e.s32(u + 0x18)
                    f.write(f"seed {seed} level {lid} unit {t}:{i} mode {m} abs {rx*5+ux},{ry*5+uy} rel {ux},{uy} flags {e.r32(u+0x1c):x} room {rx-x0},{ry-y0}\n")
                    u = e.r32(u + 0xc)
            f.flush()
    f.close()

main()
