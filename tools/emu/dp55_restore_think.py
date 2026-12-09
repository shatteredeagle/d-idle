# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp55 E3: the think of a monster game.exe REMAKES from storage (a room freed by FUN_0052d240 and brought back).
    tools/emu/run-on-worker.sh --ttl 900 dp55_restore_think.py SEEDLO-SEEDHI LEVELID [difficulty]
Per room of a populated level (the real fill, as dp55_first_think.py): every monster unit of the room is stored the way FUN_0052d240 stores it
(FUN_005433f0 -> FUN_005431f0: type 1 -> stored, then freed), the game frame is moved to 5000, then the real remake FUN_00542b40(game, room1)
(called from FUN_0052d0f0 / FUN_0052d160 as a room comes back) runs; the units now in the room are listed with their mode and the pending events.
Line: `R lid seed room stored remade | class mode ev2-frame_delta ...`  (ev2 - frame: the first think after the remake).
Never writes game data on disk."""
import sys

from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ECX
import drlg
import monsters
import objgroups


def room_units(e, room1):
    out, u = [], e.r32(room1 + 0x74)
    while u:
        out.append(u)
        u = e.r32(u + 0xe8)
    return out


def run(e, seed, lid, difficulty):
    g = monsters.new_game(e, seed, difficulty)
    e.mu.mem_write(g + 0x6a, b"\x01")
    act = monsters.act_of(e, g, lid, drlg.act_of(lid))
    lvl = drlg.find_level(e, e.r32(act + 0x48), lid)
    rooms = set()
    r = e.r32(lvl + 0x10)
    while r:
        e.call(0x61b730, ecx=r)
        rooms.add(r)
        r = e.r32(r + 0x24)
    out = []
    room1 = e.call(0x61a180, act)
    todo = []
    while room1:
        if e.r32(room1 + 0x10) in rooms:
            todo.append(room1)
        room1 = e.r32(room1 + 0x7c)
    for room1 in todo:
        e.call(0x52d0f0, ecx=g, edx=room1)
    n = 0
    for room1 in todo:
        mons = [u for u in room_units(e, room1) if e.r32(u) == 1]
        if not mons:
            continue
        for u in mons:
            e.call(0x5433f0, ecx=g, edx=u)           # FUN_0052d240's per-unit call
        left = len([u for u in room_units(e, room1) if e.r32(u) == 1])
        e.w32(g + 0xa8, 5000)
        e.call(0x542b40, ecx=g, edx=room1)
        back = [u for u in room_units(e, room1) if e.r32(u) == 1]
        desc = []
        for u in back:
            ev = [e.call(0x5415a0, t, ecx=g, edx=u) for t in range(8)]
            desc.append("%d:m%d:ev2+%d:%s" % (e.r32(u + 4), e.r32(u + 0x10), (ev[2] - 5000) if ev[2] else -1, ",".join(str(x - 5000) if x else "0" for x in ev)))
        out.append("R %d %d %d stored %d left_after_store %d remade %d | %s" % (lid, seed, n, len(mons), left, len(back), " ".join(desc)))
        e.w32(g + 0xa8, 0)
        n += 1
    return out


def main():
    lo, _, hi = sys.argv[1].partition("-")
    lid = int(sys.argv[2])
    difficulty = int(sys.argv[3]) if len(sys.argv) > 3 else 0
    e = drlg.boot()
    for seed in range(int(lo), int(hi or lo) + 1):
        try:
            for line in objgroups.quest_stubbed(e, run, seed, lid, difficulty):
                print(line)
        except Exception as err:
            print("# lid %d seed %d failed: %s" % (lid, seed, err))


if __name__ == "__main__":
    main()
