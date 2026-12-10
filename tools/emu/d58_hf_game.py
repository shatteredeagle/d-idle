#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp58: Duriel's Holy Freeze values (skill 114), game.exe's own FUN_00646ca0 (skill_calc_at) with the real Duriel monster unit as
the source and the real loaded Skills row, for skill levels 0..24 in a game of each difficulty. Never runs a game.

Copy next to mm_launch.py in a checkout of upstream tools/emu and run there (d58_hf_run.sh does):
    d58_hf_game.py game TABLES_DIR OUT
Line of OUT: diff skilllvl_unit range stat1 v1 stat2 v2 stat3 v3 | the aurastat ids read from the row (+0x54, 6 x int16) and the calc
offsets (+0x68, 6 x u32) go to the first line of each difficulty as '#' comments."""
import sys

from mm_launch import G, rows

SK_BASE_OFF, SK_STRIDE, SK_ID = 0xB98, 0x23C, 114


def s32(v):
    return v - (1 << 32) if v & 0x80000000 else v


def game(tables, out):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        u, x, y = g.unit(int(mons["duriel"]["hcIdx"]), 0)
        assert u, "spawn failed"
        row = e.r32(e.r32(0x744304) + SK_BASE_OFF) + SK_ID * SK_STRIDE
        raw = [e.r32(row + o) for o in range(0x54, 0x84, 4)]
        stats = [int.from_bytes(bytes(e.mu.mem_read(row + 0x54 + 2 * i, 2)), "little", signed=True) for i in range(6)]
        offs = [e.r32(row + 0x68 + 4 * i) for i in range(6)]
        rng = e.r32(row + 0x64)
        f.write(f"# diff {diff} unit {u:#x} row {row:#x} aurastat {stats} calc offsets range {rng:#x} stat {[hex(o) for o in offs]} raw {[hex(r) for r in raw]}\n")
        ulvl = s32(e.call(0x6447B0, ecx=u, edx=SK_ID))
        # the start Duriel's think reaches (FUN_005701b0 via FUN_006201d0): game.exe's own code, then the level tag it put on the aura's list (stat 0x15f)
        try:
            e.call(0x5701B0, SK_ID, 0xFFFFFFFF, ecx=u, edx=0)
            tag_lvl, tag_id = s32(e.call(0x625480, u, 0x15F, 0)), s32(e.call(0x625480, u, 0x15E, 0))
        except Exception as ex:  # noqa: BLE001
            tag_lvl, tag_id = f"ERR {type(ex).__name__} {ex}", ""
        f.write(f"# start FUN_005701b0 skill {SK_ID}: unit skill level {ulvl}, stat 0x15f {tag_lvl}, stat 0x15e {tag_id}\n")
        for lvl in range(0, 25):
            vals = [s32(e.call(0x646CA0, u, o, SK_ID, lvl)) for o in [rng] + offs[:3]]
            f.write(f"{diff} {lvl} {ulvl} {vals[0]} " + " ".join(f"{stats[i]} {vals[i + 1]}" for i in range(3)) + "\n")
        print("difficulty", diff, "unit skill level", ulvl)
    f.close()


if __name__ == "__main__":
    if sys.argv[1] == "game":
        game(sys.argv[2], sys.argv[3])
