# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp53: replay ONE probe line of dp53_crowd_oracle.py's cases file in game.exe and print the grid word at the asked subtile before and
after FUN_0064eda0's lift (the proof of the 'lift clears another unit's footprint' reading). Usage: dp53_crowd_repro.py CASES ID
Only the first probe of a scene replays exactly (later probes carry the earlier lifts); the others' own bits are taken as 0x100."""
import sys
import emu
from dp53_crowd_oracle import make_room, OX, OY, SIDE

def main(cases, want):
    for line in open(cases):
        f = line.split()
        if f[0] != want:
            continue
        cid, mp, ms, mask, ux, uy, tx, ty, n = (int(v) for v in f[:9])
        others = [tuple(int(v) for v in f[9 + 4 * i: 13 + 4 * i]) for i in range(n)]
        at = 9 + 4 * n
        m = int(f[at]); walls = [tuple(int(v) for v in f[at + 1 + 3 * i: at + 4 + 3 * i]) for i in range(m)]
        e = emu.Emu()
        room, words = make_room(e)
        for x, y, w in walls:
            e.mu.mem_write(words + (y * SIDE + x) * 2, w.to_bytes(2, "little"))
        for op, os_, ox, oy in others:
            e.call(0x64EA90, room, OX + ox, OY + oy, op, 0x100)
        e.call(0x64EA90, room, OX + ux, OY + uy, mp, 0x100)
        rd = lambda x, y: int.from_bytes(e.mu.mem_read(words + (y * SIDE + x) * 2, 2), "little")
        print("mover pattern", mp, "at", (ux, uy), "asks", (tx, ty), "mask", hex(mask), "others", others)
        ring = [(tx + a, ty + b) for b in (-1, 0, 1) for a in (-1, 0, 1)]
        show = lambda: " ".join(f"{c}:{rd(*c):#x}" for c in ring)
        print("words round the asked subtile before the lift:", show())
        e.call(0x64EC10, room, OX + ux, OY + uy, mp, 0x100)      # the lift alone, as FUN_0064eda0 starts
        print("after the mover's own lift (FUN_0064ec10) alone, before it asks:", show())
        e.mu.mem_write(words, bytes(0)); e.call(0x64EA90, room, OX + ux, OY + uy, mp, 0x100)      # put it back
        r = e.call(0x64EDA0, OY + uy, OX + tx, OY + ty, mp, 0x100, mask, ecx=room, edx=OX + ux) & 0xFFFF
        print("FUN_0064eda0 returned", hex(r), "(0 free); after:", show())
        return
    sys.exit("no such id")

main(sys.argv[1], sys.argv[2])
