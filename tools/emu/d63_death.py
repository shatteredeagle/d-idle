# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp63: Radament's death hook (quest record 8, slot +0xc0 = FUN_00599020) run from the real entry FUN_00543a30
(the monster-died event dispatch, as decomp62 did for Mephisto) under the upstream emulator, with a hand-built game struct
(record list, player list, fake player data) in the decomp62 style (the Rig class is that script's, trimmed).

Native: FUN_00543a30, the slot 599020, FUN_005537d0 (the player walk), the three per-player callbacks 598e20 / 598dc0 / 598fa0
and the party callback body 598d40 is NOT run (FUN_00540510 is a recorder; U what the party walk reaches), FUN_00544720
(game quest bit), FUN_00543640 (record lookup). Hooked: bit test / set / clear 0x65c310 / 0x65c360 / 0x65c3a0 (python bit table), 0x6221a0
(unit -> player data), 0x620bb0 / 0x61a1b0 (room / level of a unit), 0x619790 (the near rooms of a room), 0x558110 (the player
carries an item code), recorders for 544070, 544350 (also writes the state byte), 5455b0, 553380, 543f10, 559a30, 540510.
Prints one line per case.
    python3 d63_death.py --exe PATH_TO_GAME_EXE
"""
import argparse
import hashlib
import os
import sys
from pathlib import Path

EMU_DIR = os.environ.get("D2_UP_EMU", str(Path.home() / "d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU_DIR)
os.chdir(EMU_DIR)
import emu  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

SHA256 = "631066c1649c4ea9ffe48bf97e24c00bca1f7a6759c21150f1a79982589adaaf"
DEATH, SLOT = 0x543A30, 0x599020
RAD_CLASS, SEWERS3, TOWN = 229, 49, 40


class Rig:
    def __init__(self, exe):
        self.e = e = emu.Emu(exe)
        self.log, self.bits, self.pdata, self.room_of, self.level_of = [], {}, {}, {}, {}
        self.near, self.carries = {}, set()
        self.next_handle = 0x1000
        e.hook(0x6221A0, lambda c: self.pdata[c.arg(0)], 1)
        e.hook(0x65C310, lambda c: int((c.arg(0), c.arg(1), c.arg(2)) in self.bits), 3)
        e.hook(0x65C360, self.bit_set, 3)
        e.hook(0x65C3A0, lambda c: self.bits.pop((c.arg(0), c.arg(1), c.arg(2)), None) and 0, 3)   # bit clear
        e.hook(0x545780, lambda c: self.rec("npc_done", c.mu.reg_read(UC_X86_REG_EDX)), 1)
        e.hook(0x620BB0, lambda c: self.room_of.get(c.arg(0), 0), 1)
        e.hook(0x61A1B0, lambda c: self.level_of.get(c.arg(0), 0xFFFFFFFF), 1)
        e.hook(0x619790, self.near_rooms, 3)
        e.hook(0x558110, lambda c: int(c.arg(0) == 0x20737361 and c.mu.reg_read(UC_X86_REG_EDX) in self.carries), 1)
        e.hook(0x544070, lambda c: 0, 2)
        e.hook(0x544350, self.set_state, 2)
        e.hook(0x5455B0, lambda c: self.rec("notify", c.mu.reg_read(UC_X86_REG_EDX)), 0)
        e.hook(0x553380, lambda c: self.rec("cue", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x543F10, lambda c: self.rec("timer", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x559A30, self.drop, 5)
        e.hook(0x554630, lambda c: 1, 0)
        e.hook(0x540510, lambda c: self.rec("party", c.arg(0)), 2)
        self.game = e.alloc(0x2000)
        self.flags_game = e.alloc(0x10)
        ql = e.alloc(0x20)
        e.w32(self.game + 0x10F4, ql)
        e.w32(ql + 8, 1)
        e.w32(ql + 0xC, self.flags_game)

    def rec(self, *a):
        self.log.append(a)
        return 0

    def bit_set(self, c):
        self.bits[(c.arg(0), c.arg(1), c.arg(2))] = 1
        return 0

    def set_state(self, c):
        rec, st = c.mu.reg_read(UC_X86_REG_ECX), c.mu.reg_read(UC_X86_REG_EDX) & 0xFF
        c.mu.mem_write(rec + 0xC, bytes([st]))
        self.log.append(("state", st))
        return 0

    def drop(self, c):
        self.log.append(("drop", self.e.r32(c.mu.reg_read(UC_X86_REG_EDX) + 0xB8)))
        return 1

    def near_rooms(self, c):
        e = self.e
        room = c.arg(0)
        arr = e.alloc(0x40)
        lst = self.near.get(room, [])
        for i, r in enumerate(lst):
            e.w32(arr + 4 * i, r)
        e.w32(c.arg(1), arr)
        e.w32(c.arg(2), len(lst))
        return 1

    def handle(self):
        self.next_handle += 0x10
        return self.next_handle

    def player(self, pid, level, flags=None, room=None):
        e = self.e
        u = e.alloc(0x200)
        e.w32(u, 0)
        e.w32(u + 0xC, pid)
        pd = e.alloc(0x40)
        for d in range(3):
            h = self.handle()
            e.w32(pd + 0x10 + 4 * d, h)
            for w, b in (flags or {}).get(d, ()):
                self.bits[(h, w, b)] = 1
        self.pdata[u] = pd
        room = room or self.handle()
        self.room_of[u] = room
        self.level_of[room] = level
        return u

    def has(self, unit, diff, word, bit):
        return (self.e.r32(self.pdata[unit] + 0x10 + 4 * diff), word, bit) in self.bits

    def link_players(self, players):
        e = self.e
        prev = 0
        for u in players:
            e.w32(u + 0xE4, 0)
            if prev:
                e.w32(prev + 0xE4, u)
            prev = u
        e.w32(self.game + 0x1120, players[0])

    def quest_record(self, open_=1, state=3):
        e = self.e
        r, d = e.alloc(0x100), e.alloc(0x40)
        e.w32(r, 8)
        e.w32(r + 4, self.game)
        e.mu.mem_write(r + 9, bytes([open_]))
        e.mu.mem_write(r + 0xA, bytes([1]))      # +0xa = 1: FUN_005439a0 only calls the slot of a record with +0xa = 1 (or the dispatch's flag)
        e.mu.mem_write(r + 0xC, bytes([state]))
        e.w32(r + 0x18, d)
        e.w32(r + 0xC0, SLOT)
        e.w32(r + 0xE0, 9)
        e.w32(e.r32(self.game + 0x10F4), r)
        return r, d

    def radament(self, rec, room):
        e = self.e
        m = e.alloc(0x200)
        e.w32(m, 1)
        e.w32(m + 4, RAD_CLASS)
        e.w32(m + 8, 0x777)
        e.w32(m + 0xC, 0x777)
        node = e.alloc(8)
        e.w32(node, rec)
        e.w32(m + 0x74, node)
        self.room_of[m] = room
        self.level_of[room] = SEWERS3
        return m


def case(exe, name, diff=0, killer_flags=None, others=(), open_=1, state=3, carries_book=False, killer_far=False):
    """others: [(flags dict diff -> bits, 'same'|'near'|'far')] extra players."""
    rig = Rig(exe)
    e = rig.e
    e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
    e.mu.mem_write(rig.game + 0x6A, bytes([2]))
    rad_room, far_room = rig.handle(), rig.handle()
    rec, data = rig.quest_record(open_=open_, state=state)
    mon = rig.radament(rec, rad_room)
    kroom = far_room if killer_far else rad_room
    killer = rig.player(1, SEWERS3, killer_flags or {diff: ()}, room=kroom)
    people = [killer]
    near_room = rig.handle()
    rig.near[near_room] = [rad_room]
    for i, (fl, where) in enumerate(others):
        room = {"same": rad_room, "near": near_room, "far": far_room}[where]
        people.append(rig.player(2 + i, SEWERS3, fl, room=room))
    rig.link_players(people)
    if carries_book:
        rig.carries.add(killer)
    e.call(DEATH, killer, ecx=rig.game, edx=mon, limit=300000)
    bits = lambda u: [b for b in (0, 1, 5, 13, 14, 15) if rig.has(u, diff, 9, b)]
    res = {
        "killer_word9": bits(killer), "others_word9": [bits(u) for u in people[1:]],
        "state": e.read(rec + 0xC, 1)[0], "game_bit13": (rig.flags_game, 9, 13) in rig.bits,
        "books_owed": e.r32(data + 0xC), "drops": [x[1] for x in rig.log if x[0] == "drop"],
        "timer": len([x for x in rig.log if x[0] == "timer"]), "cues": len([x for x in rig.log if x[0] == "cue"]),
        "notify": len([x for x in rig.log if x[0] == "notify"]), "party": len([x for x in rig.log if x[0] == "party"]),
        "a8": e.r32(rec + 0xA8), "data0": e.read(data, 1)[0],
    }
    res["drop_code"] = hex(e.r32(mon + 0xB8)) if res["books_owed"] else "-"
    print(name, res)
    return res


SAID = 0x598A70     # record slot +0xcc: a player heard a line from an NPC (event +0xc player, +0x14 NPC class, +0x18 string id)


def said(exe, name, npc, string, bits, state=4, open_=1, rec_logb=0, chain=True):
    """Atma (class 176) speaks line `string` (304: the quest starts, 334: thanks, the reward) to a player with `bits`."""
    rig = Rig(exe)
    e = rig.e
    rec, data = rig.quest_record(open_=open_, state=state)
    e.w32(rec + 0xF0, 0x5991C0)                      # the chain slot (record 13's); recorded, not run
    e.mu.mem_write(rec + 0xB, bytes([rec_logb]))
    calls = []
    e.hook(0x5991C0, lambda c: calls.append("chain") or 0, 0)
    e.hook(0x544300, lambda c: calls.append(("timer", c.mu.reg_read(UC_X86_REG_EDX))) or 0, 3)
    room = rig.handle()
    player = rig.player(1, SEWERS3 if False else TOWN, {0: bits}, room=room)
    rig.link_players([player])
    ev = e.alloc(0x40)
    e.w32(ev, rig.game)
    e.w32(ev + 0xC, player)
    e.mu.mem_write(ev + 0x14, npc.to_bytes(2, "little"))
    e.mu.mem_write(ev + 0x18, string.to_bytes(2, "little"))
    e.call(SAID, ecx=rec, edx=ev, limit=300000)
    word9 = [b for b in (0, 1, 2, 3, 4, 5, 13, 14, 15) if rig.has(player, 0, 9, b)]
    states = [x[1] for x in rig.log if x[0] == "state"]
    print(name, {"word9": word9, "state": e.read(rec + 0xC, 1)[0], "set_state_calls": states, "game_bit13": (rig.flags_game, 9, 13) in rig.bits,
                 "other_calls": calls, "marked_players": len([x for x in rig.log if x[0] == "notify"]), "pending(+0x18 data +8)": e.read(data + 8, 1)[0]})


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--exe", type=Path, required=True)
    a = ap.parse_args()
    if hashlib.sha256(a.exe.read_bytes()).hexdigest() != SHA256:
        raise SystemExit("requires stock game.exe 1.14d (1.14.3.71)")
    x = str(a.exe)
    case(x, "first kill N, state 3")
    case(x, "first kill N, state 1 (never reached the lair hook)", state=1)
    case(x, "first kill N, already carries a book", carries_book=True)
    case(x, "repeat kill (bit 0)", killer_flags={0: [(9, 0)]})
    case(x, "reward due (bit 1 only)", killer_flags={0: [(9, 1)]})
    case(x, "Nightmare first kill, bit 0 only in Normal", diff=1, killer_flags={0: [(9, 0)]})
    case(x, "killer far from Radament's room", killer_far=True)
    case(x, "record closed (+9 = 0)", open_=0)
    case(x, "co-op: second player same room, third near, fourth far", others=[({0: ()}, "same"), ({0: ()}, "near"), ({0: ()}, "far")])
    case(x, "co-op: second player with bit 0 in the room", others=[({0: [(9, 0)]}, "same")])
    case(x, "co-op: second player holds a bit 1", others=[({0: [(9, 1)]}, "same")])
    ATMA = 176
    said(x, "Atma 304 first talk, state 1", ATMA, 304, (), state=1)
    said(x, "Atma 334 thanks, reward due (bits 1, 13), state 4", ATMA, 334, [(9, 1), (9, 13)], state=4)
    said(x, "Atma 334 thanks, reward due (bits 1, 13), state 5 already", ATMA, 334, [(9, 1), (9, 13)], state=5)
    said(x, "Atma 334 thanks, reward due (bit 1 only), state 4", ATMA, 334, [(9, 1)], state=4)
    said(x, "Atma 334 thanks, no bit 1 (never killed in his game)", ATMA, 334, [(9, 13)], state=4)
    said(x, "Atma 334 thanks, bits 1, 13, record closed (+9 = 0)", ATMA, 334, [(9, 1), (9, 13)], state=4, open_=0)
    print("done")


if __name__ == "__main__":
    main()
