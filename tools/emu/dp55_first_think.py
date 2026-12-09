# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp55 E1: the FIRST THINK of a monster game.exe populates (real room fill FUN_0052d0f0 -> FUN_0054ec90 ...).
    tools/emu/run-on-worker.sh --ttl 900 dp55_first_think.py SEEDLO-SEEDHI LEVELIDS [difficulty]
For every type-1 unit made by the room fill, after the fill of its room: the pending events of the unit
(FUN_005415a0(game, unit, type): frame of the earliest event of that type, 0 none), the game frame (game +0xa8),
the unit's mode (+0x10) and AI. Line: `F lid seed class mode ev0..ev7 frame`. Never writes game data (reads only).
"""
import os
import sys

from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ECX
import drlg
import monsters
import monstats
import objgroups


def run(e, seed, lid, difficulty):
    npcs = {int(r["hcidx"]) for r in monstats.table("monstats") if r.get("npc") == "1" and r.get("hcidx", "").isdigit()}
    g = monsters.new_game(e, seed, difficulty)
    e.mu.mem_write(g + 0x6a, b"\x01")           # a real LoD game has the expansion byte set (ms_spawn.py on_game)
    act = monsters.act_of(e, g, lid, drlg.act_of(lid))
    lvl = drlg.find_level(e, e.r32(act + 0x48), lid)
    made = []

    def on_unit(mu, addr, size, _):               # FUN_00552df0(ECX unit): the unit just made
        u = mu.reg_read(UC_X86_REG_ECX)
        if e.r32(u) == 1 and e.r32(u + 4) not in npcs and u not in made:
            made.append(u)
    hook = e.mu.hook_add(UC_HOOK_CODE, on_unit, begin=0x552df0, end=0x552df0)
    rooms = set()
    r = e.r32(lvl + 0x10)
    while r:
        e.call(0x61b730, ecx=r)
        rooms.add(r)
        r = e.r32(r + 0x24)
    out = []
    try:
        room1 = e.call(0x61a180, act)
        while room1:
            r = e.r32(room1 + 0x10)
            if r in rooms:
                del made[:]
                e.call(0x52d0f0, ecx=g, edx=room1)
                frame = e.r32(g + 0xa8)
                for u in made:
                    ev = [e.call(0x5415a0, t, ecx=g, edx=u) for t in range(8)]
                    out.append("F %d %d %d %d %s %d" % (lid, seed, e.r32(u + 4), e.r32(u + 0x10), ",".join(map(str, ev)), frame))
            room1 = e.r32(room1 + 0x7c)
    finally:
        e.mu.hook_del(hook)
    return out


def main():
    lo, _, hi = sys.argv[1].partition("-")
    lids = [int(x) for x in sys.argv[2].split(",")]
    difficulty = int(sys.argv[3]) if len(sys.argv) > 3 else 0
    e = drlg.boot()
    for lid in lids:
        for seed in range(int(lo), int(hi or lo) + 1):
            try:
                for line in objgroups.quest_stubbed(e, run, seed, lid, difficulty):
                    print(line)
            except Exception as err:
                print("# lid %d seed %d failed: %s" % (lid, seed, err))


if __name__ == "__main__":
    main()
