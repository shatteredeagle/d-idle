# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp47: Normal life range of the Act 1 rows, game.exe's own FUN_006538a0 (the stat maker of FUN_00573cb0).

    tools/emu/ms_run.sh d47_life.py            # prints: id level minhp maxhp

Same call as ms_stats.py game (row, expansion 1, difficulty 0, level, flags 0x0f); the level is the row's own
Level column. Output is the life range in whole points (the unit rolls min + rand(max - min + 1)).
"""
import drlg
from monstats import table

IDS = """fallen1 fallen2 fallen3 fallen4 fallenshaman1 fallenshaman2 fallenshaman3 fallenshaman4 zombie1 brute1 bloodhawk1
corruptrogue1 corruptrogue2 corruptrogue3 corruptrogue4 corruptrogue5 corruptarcher1 darkarcher1 quillrat1 quillrat2 quillrat3 quillrat4
skeleton1 skeleton2 skeleton3 skeletonarch1 skeletonarch2 skeletonarch3 skeletonarch4 skeletonarch5 skmage_fire1 skmage_ltng1 skmage_cold1
bighead1 bighead2 bighead3 bighead4 wraith1 arach1 vulture1 carver1 fetish1 fetish2 fetish3 fetish4 wolf1 vampire5 bloodraven1
cr_archer1 cr_archer2 cr_archer3 cr_archer4 cr_lancer1 cr_lancer2 cr_lancer3 cr_lancer4 corruptarcher2""".split()


def main(e):
    monstats = [r for r in table("monstats") if r.get("id") and r["id"] != "Expansion"]
    out = e.alloc(0x40)
    for row, r in enumerate(monstats):
        if r["id"].lower() not in IDS:
            continue
        level = int(r.get("level") or 0)
        e.mu.mem_write(out, bytes(0x40))
        ok = e.call(0x6538a0, row, 1, 0, level, 0x0f, out)
        if ok:
            print(r["id"].lower(), level, e.s32(out), e.s32(out + 4))
        else:
            print(r["id"].lower(), level, "none")


if __name__ == "__main__":
    main(drlg.boot())
