# SPDX-License-Identifier: GPL-3.0-or-later
"""HIREPACK: the NPC proxy records FUN_00536070 builds in a real new game (V run).

    uv run python hp_recs.py <seed>

One line per used record: class, bytes +0x20..+0x27 (+0x20 stock made, +0x21 hire list made,
+0x22 act byte, +0x23 gate FUN_00578b30 tests). Run from the upstream tools/emu with
PYTHONPATH=<this dir>.
"""
import sys

import drlg
import monsters


def dump(e, seed):
    g = monsters.new_game(e, seed)
    ptr = e.r32(g + 0x1d24)
    table = e.r32(ptr + 4)
    out = []
    for k in range(0x40):
        rec = table + 0x44 * k
        cls = e.r32(rec)
        if cls:
            flags = bytes(e.mu.mem_read(rec + 0x20, 8))
            out.append(f"{cls:#x} {cls} {flags.hex(' ')}")
    return "\n".join(out)


if __name__ == "__main__":
    print(dump(drlg.boot(), int(sys.argv[1], 0)))
