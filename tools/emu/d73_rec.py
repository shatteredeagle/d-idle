# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73 Q1: the quest records game.exe's own FUN_00545d80 builds in a new LoD game (FUN_00543640 looks one up by quest id).
Prints per quest id: record fields +0 (id), +8 (act), +9, +0xb, +0xc, +0xe0 (quest word index), and the nonzero callback dwords.
    python3 d73_rec.py [difficulty]
"""
import os, sys
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import drlg, monsters

def main():
    diff = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    e = drlg.boot()
    g = monsters.new_game(e, 3, diff)
    print("# id  rec  +0 +8act +9 +b +c +e0 | dwords+0x1c..+0x48 and +0xa8")
    for q in range(0, 48):
        r = e.call(0x543640, ecx=g, edx=q)
        if not r:
            print(f"{q:2d} none"); continue
        d = [e.r32(r + o) for o in (0, 0xe0)]
        b = [e.read(r + o, 1)[0] for o in (8, 9, 0xb, 0xc)]
        cb = [hex(e.r32(r + o)) for o in range(0x1c, 0x4c, 4)]
        print(f"{q:2d} {r:#x} id={d[0]:#x} act={b[0]} open={b[1]} logb={b[2]} state={b[3]} word={d[1]} {' '.join(cb)}")

main()
