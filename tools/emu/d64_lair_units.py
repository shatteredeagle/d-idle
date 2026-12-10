#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp64: Duriel's Lair (level 73) as game.exe builds it: every room's units (drlg.units_dump: type:id mode x,y flags; type 1 monster, 2 object, 5 warp)
and the level rectangle, for the distance between the arrival and Duriel.  d64_lair_units.py OUT [SEED]. No writes."""
import sys

import drlg
import monsters
import objgroups


def run(out, seed):
    e = drlg.boot()
    g = monsters.new_game(e, seed, 0)
    act = monsters.act_of(e, g, 73, drlg.act_of(73))
    lvl = drlg.find_level(e, e.r32(act + 0x48), 73)
    drlg.bring_up(e, lvl, seed, "list")
    x0, y0 = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
    w, h = e.s32(lvl + 0x24), e.s32(lvl + 0x28)
    open(out, "w").write(f"level origin tiles {x0},{y0} size {w}x{h} tiles\n" + drlg.units_dump(e, lvl) + "\n")


if __name__ == "__main__":
    run(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 1)
