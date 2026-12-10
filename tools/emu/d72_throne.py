# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp72: the Throne of Destruction's Baal think (MonAI 134, FUN_005ef320) run from its entry on fake units, with game.exe's
own code native for everything that decides: the think, the unit search FUN_005dd0b0 (kind 3, the "anyone near" test) and its
callback FUN_005dc870, the distance FUN_005dc380, the alive test FUN_005541b0, the side test FUN_00554200 -> FUN_00650d70,
the wave cast FUN_005ef210 (the control block updates). Never runs a game.

    . $D2_EMU_DIR/env.sh; $PY d72_throne.py --exe $GAMEEXE

Real entry rule (decomp58c): ecx = game, edx = Baal's unit, one stack argument: the AI parameter block {+0 control, +8 target unit,
+0x1c the MonStats row}; the control block holds +0x14 waves sent, +0x18 flags (bit 0 = the Corpse Explode cast is done, bit 1 =
a wave was cast), +0x1c next frame. The MonStats row is a fake with the real class 543 fields (aip1 25 25 25, Skill1 87 Decrepify
level 10), read from the booted tables (decomp72 doc).

Hooked, recorded (the acts, not the claim): FUN_005dead0 (cast), FUN_005de080 (stand), FUN_00574370 (change class) and its
bookkeeping, FUN_00659b80 / FUN_00586b30 / FUN_00647280 / FUN_006439f0 / FUN_00644560 / FUN_00554010 (superunique and skill
table lookups the wave cast makes), unit infrastructure (room of unit FUN_00620bb0, near rooms FUN_00619790, positions
FUN_006488c0 / FUN_00648900, alignment FUN_006259b0, radius FUN_00620510 = 0: MonStats row +0xd0 is 0 for class 543, V run on the booted
tables). Fillers are fake monster units (type 1); their mode, flag +0xc6, alignment and position are the case parameters.
"""
import argparse
import os
import sys
from pathlib import Path

EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU)
os.chdir(EMU)
import emu  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

THINK = 0x5EF320
BAAL_X, BAAL_Y = 15090, 5014


class Rig:
    def __init__(self, exe):
        self.e = e = emu.Emu(exe)
        self.log = []
        self.pos = {}                      # path pointer -> (x, y)
        self.align = {}                    # unit -> alignment
        self.units = []                    # units of the one room, newest first (the room list order)
        self.has_state = 0
        self.game = e.alloc(0x2000)
        e.w32(self.game + 0xA8, 1000)      # frame counter
        self.room = e.alloc(0x100)
        self.room_list = e.alloc(0x10)
        e.w32(self.room_list, self.room)
        rec = self.rec
        e.hook(0x620BB0, lambda c: self.room, 1)
        e.hook(0x619790, self.near_rooms, 3)
        e.hook(0x6488C0, lambda c: self.pos[c.arg(0)][0], 1)
        e.hook(0x648900, lambda c: self.pos[c.arg(0)][1], 1)
        e.hook(0x6259B0, lambda c: self.align.get(c.arg(0), 0), 1)
        e.hook(0x620510, lambda c: 0, 1)
        e.hook(0x5DEAD0, lambda c: rec("skill", c.arg(1), c.arg(3), c.arg(4)), 5)
        e.hook(0x5DE080, lambda c: rec("stand", c.arg(0)), 1)
        e.hook(0x574370, lambda c: rec("convert", c.arg(0)), 2)
        e.hook(0x541860, lambda c: 0, 0)
        e.hook(0x5B0E00, lambda c: 0, 2)
        e.hook(0x639DB0, lambda c: 0, 3)
        e.hook(0x6251F0, lambda c: 0, 5)
        e.hook(0x659B80, lambda c: rec("su", c.arg(1)) or 0x7700 + c.arg(1), 2)
        e.hook(0x586B30, lambda c: c.mu.reg_read(UC_X86_REG_ECX), 0)
        e.hook(0x647280, lambda c: 0, 6)
        e.hook(0x6439F0, lambda c: 1, 0)
        e.hook(0x644560, lambda c: 0, 2)
        e.hook(0x554010, lambda c: self.game, 0)
        e.hook(0x45C4B0, lambda c: self.skill_row, 0)
        e.hook(0x6556E0, lambda c: self.su_row(c.arg(0)), 1)
        e.hook(0x571C00, lambda c: 0, 0)
        e.hook(0x553380, lambda c: rec("event", c.mu.reg_read(UC_X86_REG_EDX)), 1)
        e.hook(0x639DF0, lambda c: self.has_state, 2)
        self.skill_row = e.alloc(0x200)
        e.mu.mem_write(self.skill_row + 0x80, b"\xff\xff\xff\xff")   # no state tests
        self.row = e.alloc(0x1A8)
        for d in range(3):
            e.mu.mem_write(self.row + 0x56 + 2 * d, (25).to_bytes(2, "little"))
        e.mu.mem_write(self.row + 0x170, (87).to_bytes(2, "little"))
        e.mu.mem_write(self.row + 0x180, bytes([10]))
        self.ctl = e.alloc(0x40)
        self.params = e.alloc(0x40)
        self.target = self.unit(BAAL_X - 8, BAAL_Y, link=False)
        self.baal = self.unit(BAAL_X, BAAL_Y, link=False)
        e.w32(self.params, self.ctl)
        e.w32(self.params + 8, self.target)
        e.w32(self.params + 0x1C, self.row)
        e.mu.mem_write(self.baal + 0x20, (12345).to_bytes(4, "little") + (67).to_bytes(4, "little"))   # unit random seed

    SU_CLASS = {61: 62, 62: 105, 63: 557, 64: 558, 65: 571}      # SuperUniques.txt 61..65 -> MonStats class (decomp70 Q11, D)

    def su_row(self, su):
        row = self.e.alloc(0x10)
        self.e.w32(row + 4, self.SU_CLASS.get(su, 0))
        return row

    def rec(self, *a):
        self.log.append(a)
        return 0

    def near_rooms(self, c):
        self.e.w32(c.arg(1), self.room_list)
        self.e.w32(c.arg(2), 1)
        return 0

    def unit(self, x, y, mode=1, align=0, flagc6=0, link=True, cls=229):
        e = self.e
        u = e.alloc(0x200)
        path = e.alloc(0x40)
        self.pos[path] = (x, y)
        e.w32(u, 1)
        e.w32(u + 4, cls)
        e.w32(u + 0x10, mode)
        e.w32(u + 0x2C, path)
        e.mu.mem_write(u + 0xC6, bytes([flagc6]))
        self.align[u] = align
        if link:
            self.units.insert(0, u)
            self.relink()
        return u

    def relink(self):
        e = self.e
        prev = 0
        e.w32(self.room + 0x74, self.units[0] if self.units else 0)
        for u in self.units:
            e.w32(u + 0xE8, 0)
            if prev:
                e.w32(prev + 0xE8, u)
            prev = u

    def clear(self):
        self.units = []
        self.relink()

    def run(self, waves, flags, nxt, frame=1000, seed=None):
        e = self.e
        e.w32(self.game + 0xA8, frame)
        e.w32(self.ctl + 0x14, waves)
        e.w32(self.ctl + 0x18, flags)
        e.w32(self.ctl + 0x1C, nxt)
        if seed is not None:
            e.mu.mem_write(self.baal + 0x20, seed[0].to_bytes(4, "little") + seed[1].to_bytes(4, "little"))
        self.log.clear()
        e.call(THINK, self.params, ecx=self.game, edx=self.baal, limit=400000)
        return list(self.log), e.r32(self.ctl + 0x14), e.r32(self.ctl + 0x18), e.r32(self.ctl + 0x1C)


def fmt(res):
    acts, w, f, n = res
    return f"{acts} -> waves {w} flags {f:#x} next {n}"


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--exe", type=Path, required=True)
    a = ap.parse_args()
    r = Rig(str(a.exe))
    print("# a. alone: the acts by (waves sent, flags) and the frame")
    for waves, flags in ((0, 0), (0, 1), (1, 1), (4, 1), (5, 0), (5, 1)):
        print(f"waves {waves} flags {flags}: {fmt(r.run(waves, flags, 1000))}")
    print(f"next frame in the future (flags 1): {fmt(r.run(0, 1, 1100))}")
    print(f"next frame 0: {fmt(r.run(0, 1, 0))}")
    print("# b. one other living monster (alignment 0), waves 0, flags 1: where the count flips (distance from Baal)")
    for axis, pts in (("dx", [(d, 0) for d in range(60, 67)]), ("dy", [(0, d) for d in range(60, 67)]),
                      ("diag", [(d, d) for d in range(40, 46)]), ("knight", [(60, 8), (60, 10), (61, 10), (62, 4), (64, 0)])):
        for dx, dy in pts:
            r.clear()
            r.unit(BAAL_X + dx, BAAL_Y + dy)
            near = (2 * max(abs(dx), abs(dy)) + min(abs(dx), abs(dy))) // 2
            print(f"{axis} ({dx},{dy}) octagon {near}: {fmt(r.run(0, 1, 1000))}")
    print("# c. what kind of unit counts (one unit 10 subtiles away, waves 0, flags 1)")
    for name, kw in (("alive, alignment 0", {}), ("alive, alignment 1", {"align": 1}), ("alive, alignment 2", {"align": 2}),
                     ("mode 12 (dead)", {"mode": 12}), ("mode 0 (death)", {"mode": 0}), ("flag +0xc6 bit 0", {"flagc6": 1}),
                     ("mode 8 (attack)", {"mode": 8}), ("mode 6 (get hit)", {"mode": 6})):
        r.clear()
        r.unit(BAAL_X + 10, BAAL_Y, **kw)
        print(f"{name}: {fmt(r.run(0, 1, 1000))}")
    print("# d. a near filler at flags 0 and at waves 5")
    r.clear()
    r.unit(BAAL_X + 10, BAAL_Y)
    print(f"near filler, flags 0: {fmt(r.run(0, 0, 1000))}")
    print(f"near filler, waves 5 flags 1: {fmt(r.run(5, 1, 1000))}")
    print("# e. a near filler: Decrepify (skill 87) or stand 10, by the unit's random seed (aip1 25 percent)")
    out = []
    for s in range(60):
        res = r.run(0, 1, 1000, seed=(1000 + 37 * s, 67 + s))
        out.append("curse" if any(x[0] == "skill" for x in res[0]) else "stand")
    print(f"60 seeds: curse {out.count('curse')} stand {out.count('stand')}")
    print("# f. the wave table: superunique ids the cast asks for, waves 0..4 (alone, flags 1)")
    r.clear()
    for w in range(5):
        res = r.run(w, 1, 1000)
        print(f"waves {w}: {[x for x in res[0] if x[0] in ('su', 'skill')]} -> waves {res[1]} flags {res[2]:#x} next {res[3]}")


if __name__ == "__main__":
    main()
