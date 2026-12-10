# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp62: game.exe's code for Mephisto's death, the red portal and who may enter it.

Run (worker or any box with the upstream emu checkout; see the doc, section 2):
    D62_EMU=~/d2d-lab/scratch-dp51/tools/emu python3 d62_mephisto_death.py --exe /path/to/game.exe

Real entries (decomp58c rule): the death is driven from FUN_00543a30 (the monster-died event: it picks the
killer, then walks the dying unit's quest-record list and calls each record's +0xc0 slot, here FUN_005bc8b0);
the portal object's code is run from its objects.txt InitFn 44 (FUN_005bcbf0) and OperateFn 46 (FUN_00584750);
the bind is FUN_005b1cf0 (BaseId switch). Native: all of those and FUN_005537d0 (the per-player walk),
FUN_005bc190 / 5bc7c0 / 5bc810 / 5bc870 (per-player callbacks), FUN_00543640 (record lookup), FUN_00544720,
FUN_00058f090 (merc owner). Hooked (not the claim): bit test / set 0x65c310 / 0x65c360 (a python bit set),
0x6221a0 (unit -> player data), rooms and levels (0x620bb0, 0x61a1b0), unit lookup 0x552f60, mode set 0x624690,
event add 0x5417d0, drop 0x559a30, client / progression 0x5531c0 / 0x538680, the log sender 0x544350.
Prints one line per case, then `ok` or a failing line and exit 1.
"""
import argparse
import hashlib
import os
import sys
from pathlib import Path

EMU_DIR = os.environ.get("D62_EMU", str(Path.home() / "d2d-lab/scratch-dp51/tools/emu"))
sys.path.insert(0, EMU_DIR)
os.chdir(EMU_DIR)
import emu  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

SHA256 = "631066c1649c4ea9ffe48bf97e24c00bca1f7a6759c21150f1a79982589adaaf"
DEATH, GUARDIAN_DEATH = 0x543A30, 0x5BC8B0
HELL_INIT, BRIDGE_INIT, HELL_OPERATE = 0x5BCBF0, 0x5BCB90, 0x584750
BIND = 0x5B1CF0
MEPH_CLASS = 242                        # monstats id 242 mephisto; BaseId 0xf2
DURANCE3, DURANCE2, FORTRESS = 0x66, 0x65, 0x67   # level ids 102, 101, 103


class Rig:
    def __init__(self, exe):
        self.e = emu.Emu(exe)
        self.log = []
        self.bits = {}                    # (flags handle, word, bit) -> 1
        self.pdata = {}                   # player unit -> player data
        self.room_of = {}                 # unit -> room handle
        self.level_of = {}                # room handle -> level id
        self.units = {}                   # (type, id) -> unit
        self.next_handle = 0x1000
        e = self.e
        e.hook(0x6221A0, lambda c: self.pdata[c.arg(0)], 1)
        e.hook(0x65C310, self.bit_test, 3)
        e.hook(0x65C360, self.bit_set, 3)
        e.hook(0x620BB0, lambda c: self.room_of.get(c.arg(0), 0), 1)
        e.hook(0x61A1B0, lambda c: self.level_of.get(c.arg(0), 0xFFFFFFFF), 1)
        e.hook(0x552F60, self.find_unit, 1)
        e.hook(0x624690, lambda c: self.rec("mode", c.arg(0), c.arg(1)), 2)
        e.hook(0x5417D0, self.add_event, 4)
        e.hook(0x559A30, self.drop, 5)
        e.hook(0x640E90, lambda c: self.row, 1)
        e.hook(0x5531C0, lambda c: self.client(c), 2)
        e.hook(0x538680, self.progress, 0)
        e.hook(0x544350, self.set_state, 2)
        e.hook(0x544070, lambda c: 0, 2)
        e.hook(0x639DF0, lambda c: 0, 2)
        e.hook(0x5A0180, lambda c: 0, 0)
        e.hook(0x545760, self.sweep_flag, 0)
        e.hook(0x540510, lambda c: self.rec("partycb", c.mu.reg_read(UC_X86_REG_ECX), c.arg(0)), 2)
        e.hook(0x554630, lambda c: 1, 0)
        e.hook(0x553380, lambda c: self.rec("cue", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x545920, lambda c: self.rec("log", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x543F10, lambda c: self.rec("timer", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x546AC0, lambda c: self.rec("transfer", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0), c.arg(1)), 2)
        e.hook(0x53AEC0, lambda c: self.rec("moveto", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0), c.arg(1)), 2)
        e.hook(0x660E00, lambda c: 0, 2)
        self.row = e.alloc(0x200)
        e.w32(self.row + 0xDC, 30 << 8)   # objects.txt 342 FrameCnt1 = 30 (D), stored x256
        self.game = e.alloc(0x2000)
        self.flags_game = e.alloc(0x10)
        ql = e.alloc(0x20)
        e.w32(self.game + 0x10F4, ql)
        e.w32(ql + 8, 1)
        e.w32(ql + 0xC, self.flags_game)
        e.w32(self.game + 0xA8, 5000)      # frame counter

    # ---- hooks
    def rec(self, *a):
        self.log.append(a)
        return 0

    def bit_test(self, c):
        return int((c.arg(0), c.arg(1), c.arg(2)) in self.bits)

    def bit_set(self, c):
        self.bits[(c.arg(0), c.arg(1), c.arg(2))] = 1
        self.log.append(("bitset", c.arg(0), c.arg(1), c.arg(2)))
        return 0

    def find_unit(self, c):
        return self.units.get((c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 0)

    def add_event(self, c):
        self.log.append(("event", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0), c.arg(1)))
        return 0

    def drop(self, c):
        self.log.append(("drop", c.mu.reg_read(UC_X86_REG_EDX), self.e.r32(c.mu.reg_read(UC_X86_REG_EDX) + 0xB8)))
        return 1

    def client(self, c):
        return c.arg(0) | 0x100000        # a client handle that names the unit... see progress

    def progress(self, c):
        self.log.append(("progress", c.mu.reg_read(UC_X86_REG_ECX), c.mu.reg_read(UC_X86_REG_EDX)))
        return 0

    def set_state(self, c):
        rec = c.mu.reg_read(UC_X86_REG_ECX)
        st = c.mu.reg_read(UC_X86_REG_EDX) & 0xFF
        c.mu.mem_write(rec + 0xC, bytes([st]))
        self.log.append(("state", st))
        return 0

    def sweep_flag(self, c):
        self.log.append(("sweepflag", c.mu.reg_read(UC_X86_REG_EDX) & 0xFF))
        return 0

    # ---- fixtures
    def handle(self):
        self.next_handle += 0x10
        return self.next_handle

    def player(self, pid, level, diff, bits=(), flags=None):
        """A player unit in `level`; `bits` are word 0x16 bits already set for difficulty `diff` (a dict diff -> bits)."""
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
        room = self.handle()
        self.room_of[u] = room
        self.level_of[room] = level
        self.units[(0, pid)] = u
        return u

    def flags_of(self, unit, diff):
        return self.e.r32(self.pdata[unit] + 0x10 + 4 * diff)

    def has(self, unit, diff, word, bit):
        return (self.flags_of(unit, diff), word, bit) in self.bits

    def link_players(self, players):
        e = self.e
        prev = 0
        for u in players:
            e.w32(u + 0xE4, 0)
            if prev:
                e.w32(prev + 0xE4, u)
            prev = u
        e.w32(self.game + 0x1120, players[0] if players else 0)

    def quest_record(self, open_=1, state=5, data_made=1, hellgate=None):
        e = self.e
        r = e.alloc(0x100)
        d = e.alloc(0x40)
        e.w32(r, 0x14)
        e.w32(r + 4, self.game)
        e.mu.mem_write(r + 9, bytes([open_]))
        e.mu.mem_write(r + 0xC, bytes([state]))
        e.w32(r + 0x18, d)
        e.w32(r + 0xC0, GUARDIAN_DEATH)
        e.w32(self.game + 0x10F4, e.r32(self.game + 0x10F4))
        ql = e.r32(self.game + 0x10F4)
        e.w32(ql, r)                      # first record
        e.mu.mem_write(d + 1, bytes([data_made]))
        if hellgate:
            e.w32(d + 4, e.r32(hellgate + 0xC))
        return r, d

    def monster(self, rec, cls=MEPH_CLASS):
        e = self.e
        m = e.alloc(0x200)
        e.w32(m, 1)
        e.w32(m + 4, cls)
        e.w32(m + 8, 0x777)
        e.w32(m + 0xC, 0x777)
        node = e.alloc(8)
        e.w32(node, rec)
        e.w32(m + 0x74, node)
        room = self.handle()
        self.room_of[m] = room
        self.level_of[room] = DURANCE3
        return m

    def hellgate(self, level=DURANCE3):
        e = self.e
        o = e.alloc(0x200)
        e.w32(o, 2)
        e.w32(o + 4, 342)
        e.w32(o + 0xC, 0x555)
        self.units[(2, 0x555)] = o
        return o


def r8(e, a):
    return e.read(a, 1)[0]


def death_case(exe, name, diff=0, killer_bits=(), others=(), open_=1, made=1, merc=False, expect=None):
    """Mephisto dies; others = [(level, bits)] extra players in the game; killer_bits = [(word, bit)]."""
    rig = Rig(exe)
    e = rig.e
    e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
    e.mu.mem_write(rig.game + 0x6A, bytes([2]))
    kflags = killer_bits if isinstance(killer_bits, dict) else {diff: killer_bits}
    killer = rig.player(1, DURANCE3, diff, flags=kflags)
    people = [killer]
    for i, (lvl, bits) in enumerate(others):
        people.append(rig.player(2 + i, lvl, diff, flags={diff: bits}))
    rig.link_players(people)
    gate = rig.hellgate()
    rec, data = rig.quest_record(open_=open_, state=5, data_made=made, hellgate=gate)
    mon = rig.monster(rec)
    k = killer
    if merc:
        # a hireling (unit type 1) whose owner record (+0x14 -> +0x28 -> +0x28/+0x2c/+0x30) names the player
        m2 = e.alloc(0x200)
        e.w32(m2, 1)
        e.w32(m2 + 4, 271)
        d1 = e.alloc(0x40)
        d2 = e.alloc(0x40)
        e.w32(m2 + 0x14, d1)
        e.w32(d1 + 0x28, d2)
        e.w32(d2 + 0x28, 1)
        e.w32(d2 + 0x2C, 1)               # owner id
        e.w32(d2 + 0x30, 0)               # owner type 0 = player
        k = m2
    e.call(DEATH, k, ecx=rig.game, edx=mon, limit=200000)
    res = {
        "killer_bits": [b for b in (0, 0xB, 0xD, 0xE) if rig.has(killer, diff, 0x16, b)],
        "others": [[b for b in (0, 0xB, 0xD, 0xE) if rig.has(u, diff, 0x16, b)] for u in people[1:]],
        "bit0_by_diff": [rig.has(killer, d, 0x16, 0) for d in range(3)],
        "rec_state": r8(e, rec + 0xC), "data_c": e.r32(data + 0xC), "data0": r8(e, data), "owed": e.r32(data + 0x1C),
        "game_bit13": (rig.flags_game, 0x16, 0xD) in rig.bits,
        "drops": [x for x in rig.log if x[0] == "drop"],
        "drop_code": e.r32(mon + 0xB8),
        "modes": [x[1:] for x in rig.log if x[0] == "mode"],
        "events": [x[2:] for x in rig.log if x[0] == "event"],
        "progress": len([x for x in rig.log if x[0] == "progress"]),
        "timer": [x[1:] for x in rig.log if x[0] == "timer"],
        "log": [x[1:] for x in rig.log if x[0] == "log"],
        "cues": len([x for x in rig.log if x[0] == "cue"]),
        "partycb": len([x for x in rig.log if x[0] == "partycb"]),
        "gate_id": rig.e.r32(gate + 0xC), "gate": gate,
    }
    print(name, {k_: v for k_, v in res.items() if k_ != "gate"})
    if expect:
        for key, want in expect.items():
            got = res[key]
            if got != want:
                raise AssertionError(f"{name}: {key} = {got!r}, wanted {want!r}")
    return res


def portal_cases(exe):
    # InitFn 44 (FUN_005bcbf0): the object's mode at its creation
    for lvl, state, made in ((DURANCE3, 0, 0), (DURANCE3, 5, 0), (DURANCE3, 2, 0), (DURANCE3, 2, 1), (0x68, 0, 0)):
        rig = Rig(exe)
        e = rig.e
        gate = rig.hellgate()
        e.w32(gate + 0xC, 0x600)
        rec, data = rig.quest_record(state=0, data_made=made)
        e.w32(data + 0xC, state)
        ev = e.alloc(0x20)
        room = rig.handle()
        rig.level_of[room] = lvl
        e.w32(ev, rig.game)
        e.w32(ev + 4, gate)
        e.w32(ev + 8, room)
        e.call(HELL_INIT, ecx=ev, limit=100000)
        print("hellgate InitFn: level", lvl, "record data+0xc", state, "-> mode", [x[2] for x in rig.log if x[0] == "mode"],
              "data+1", r8(e, data + 1), "data+4", hex(e.r32(data + 4) & 0xFFFFFFFF))
    # the bridge InitFn 45 (FUN_005bcb90)
    for state_mode in (0, 2):
        rig = Rig(exe)
        e = rig.e
        rec, data = rig.quest_record(state=0)
        e.w32(data + 0x10, state_mode)
        br = rig.hellgate()
        ev = e.alloc(0x20)
        e.w32(ev, rig.game)
        e.w32(ev + 4, br)
        e.call(BRIDGE_INIT, ecx=ev, limit=100000)
        print("bridge InitFn: record data+0x10", state_mode, "-> mode", [x[2] for x in rig.log if x[0] == "mode"],
              "event7", [x[2:] for x in rig.log if x[0] == "event"])
    # OperateFn 46 (FUN_00584750): who may use it
    table = {}
    for bits, name in (((), "no bits"), (((0x16, 0),), "bit 0"), (((0x16, 0xD),), "bit 13"), (((0x16, 0xE),), "bit 14 only"),
                       (((0x16, 0xB),), "bit 11 only"), (((0x16, 0), (0x17, 0)), "bit 0 and word 0x17 bit 0")):
        for lvl in (DURANCE3,):
            for mode in (0, 1, 2):
                rig = Rig(exe)
                e = rig.e
                player = rig.player(1, lvl, 0, flags={0: bits})
                gate = rig.hellgate()
                e.w32(gate + 0x10, e.alloc(0x40))
                e.w32(gate + 0x10 + 0x4, 0)
                room = rig.handle()
                rig.level_of[room] = lvl
                rig.room_of[gate] = room
                ev = e.alloc(0x20)
                e.w32(ev, rig.game)
                e.w32(ev + 4, gate)
                e.w32(ev + 8, player)
                e.mu.mem_write(gate + 0x24, bytes([mode]))      # object mode (not read by the function: see the doc)
                e.call(HELL_OPERATE, ecx=ev, limit=100000)
                ops = [x[0] for x in rig.log if x[0] in ("transfer", "moveto")]
                moved = [x[2] for x in rig.log if x[0] == "moveto"]
                table.setdefault(name, set()).add((tuple(ops), tuple(moved)))
    for name, outs in table.items():
        print("hellgate OperateFn:", name, "->", sorted(outs))
    # an object without data is refused
    rig = Rig(exe)
    e = rig.e
    player = rig.player(1, DURANCE3, 0, flags={0: ((0x16, 0),)})
    gate = rig.hellgate()
    ev = e.alloc(0x20)
    e.w32(ev, rig.game)
    e.w32(ev + 4, gate)
    e.w32(ev + 8, player)
    e.call(HELL_OPERATE, ecx=ev, limit=100000)
    print("hellgate OperateFn: bit 0 but the object has no data (+0x10 = 0):", [x[0] for x in rig.log if x[0] in ("transfer", "moveto")])


def bind_cases(exe):
    """FUN_005b1cf0 (called from the monster make): which quest record / modifier a class is bound to."""
    for cls, base in ((242, 242), (704, 242)):
        rig = Rig(exe)
        e = rig.e
        calls = []
        e.hook(0x5436B0, lambda c: calls.append(("record", c.arg(0))) or 1, 1)
        e.hook(0x5A4850, lambda c: calls.append(("mod", c.arg(0), c.arg(1))) or 1, 2)
        tbl = e.alloc(0x2000)
        rows = e.alloc(0x1A8 * 800)
        e.w32(tbl + 0xA78, rows)
        e.w32(tbl + 0xA80, 800)
        for i in range(800):
            e.mu.mem_write(rows + i * 0x1A8 + 2, (base if i in (242, 704) else 0).to_bytes(2, "little"))
        e.w32(0x744304, tbl)
        desc = e.alloc(0x20)
        e.w32(desc, rig.game)
        e.w32(desc + 4, 0)
        e.w32(desc + 0xC, cls)
        unit = e.alloc(0x200)
        e.w32(unit, 1)
        e.call(BIND, ecx=unit, regs={"eax": desc}, limit=100000)
        print("bind: class", cls, "(BaseId", base, ") ->", calls)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--exe", type=Path, required=True)
    args = ap.parse_args()
    if hashlib.sha256(args.exe.read_bytes()).hexdigest() != SHA256:
        raise SystemExit("requires stock game.exe 1.14d (1.14.3.71)")
    exe = str(args.exe)
    # 1. who gets the quest word, the soulstone, and what the kill does for every case
    first = death_case(exe, "first kill, Normal", diff=0)
    death_case(exe, "repeat kill, Normal (bit 0 already set)", diff=0, killer_bits=[(0x16, 0)])
    death_case(exe, "first kill in Nightmare, bit 0 set in Normal only", diff=1, killer_bits={0: [(0x16, 0)]})
    death_case(exe, "first kill in Hell, bit 0 set in Normal and Nightmare", diff=2, killer_bits={0: [(0x16, 0)], 1: [(0x16, 0)]})
    death_case(exe, "repeat kill with report pending (bits 0, 0xb)", diff=0, killer_bits=[(0x16, 0), (0x16, 0xB)])
    death_case(exe, "first kill, bit 0xb already set", diff=0, killer_bits=[(0x16, 0xB)])
    death_case(exe, "record closed (+9 = 0)", diff=0, open_=0)
    death_case(exe, "hellgate never made (data+1 = 0)", diff=0, made=0)
    death_case(exe, "merc kills", diff=0, merc=True)
    death_case(exe, "party: one in Durance 3, one in the town", diff=0,
               others=[(DURANCE3, ()), (0x4B, ())])
    death_case(exe, "party: one in Durance 3 with bit 0 set", diff=0, others=[(DURANCE3, [(0x16, 0)])])
    death_case(exe, "party: one in Durance 2", diff=0, others=[(DURANCE2, ())])
    portal_cases(exe)
    bind_cases(exe)
    print("done")


if __name__ == "__main__":
    main()
