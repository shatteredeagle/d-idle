# SPDX-License-Identifier: GPL-3.0-or-later
"""game.exe's corpse experience step (FUN_0057f700 0x57f80d..0x57f888) as the oracle (card corpsed2).

    python3 cd2_corpse_step.py gen N SEED > cases.tsv      # told values, one per line
    python3 cd2_corpse_step.py game cases.tsv > game.tsv   # id told corpse_exp
    python3 cd2_corpse_step.py d2d cases.tsv > d2d.tsv     # d2d's `exp_lost * 75 / 100` (int64) replica
    diff game.tsv d2d.tsv

The told value goes through game.exe's real store FUN_005391e0 (record +0x508) into the dying player's
record; the real slice 0x57f80d..0x57f888 runs (FUN_00539210 getter, the compare at 0x100000, the
divide/multiply, the real stat setter FUN_00627260 on the corpse unit); the corpse's experience is read back
with the real getter FUN_00625480 (stat 0xd). Nothing in the arithmetic is hooked. Needs the emulator
environment of docs/emu-image.md (skill_tips, emu on PYTHONPATH).
"""
import random
import sys

import skill_tips

SLICE_START, SLICE_END = 0x57f80d, 0x57f888


def gen(n, seed):
    r = random.Random(seed)
    edge = [0, 1, 99, 100, 101, 149, 150, 1048575, 1048576, 1048577, 1048599, 1048600, 1048601, 1048623, 1048624,
            57266230, 57266231, 57266232, 0x7ffffffe, 0x7fffffff]
    edge += list(range(1048570, 1048720))
    out = edge[:]
    while len(out) < n:
        k = r.random()
        if k < 0.4: out.append(r.randrange(0, 1 << 20))
        elif k < 0.8: out.append(r.randrange(1 << 20, 1 << 28))
        else: out.append(r.randrange(1 << 28, 1 << 31))
    return out[:n]


class Slice:
    def __init__(self):
        self.e = e = skill_tips.boot()
        self.rec = e.alloc(0x600)        # the dying player's record (+0x508 holds the told value)
        self.unit = e.alloc(0x200)       # the corpse unit
        self.stat_list = e.alloc(0x100)
        self.stack = e.alloc(0x2000)
        e.w32(self.unit + 0x5C, self.stat_list)
        e.w32(self.unit + 0xc, 0x1234)

    def run(self, told):
        e = self.e
        e.mu.mem_write(self.stat_list, bytes(0x100))
        e.w32(self.stat_list + 0x10, 0x80000000)
        e.call(0x5391e0, ecx=self.rec, edx=told)                    # the real store
        sp = self.stack + 0x1000
        mu = e.mu
        from unicorn.x86_const import (UC_X86_REG_ESP, UC_X86_REG_EBP, UC_X86_REG_ESI, UC_X86_REG_EDI)
        mu.reg_write(UC_X86_REG_ESP, sp)
        mu.reg_write(UC_X86_REG_EBP, sp + 0x100)
        mu.reg_write(UC_X86_REG_ESI, self.rec)
        mu.reg_write(UC_X86_REG_EDI, self.unit)
        mu.emu_start(SLICE_START, SLICE_END)
        return e.call(0x625480, self.unit, 0xd, 0) & 0xFFFFFFFF


def d2d_rule(told):
    # components/game/world/travel.cpp:438, `actor->exp_lost * 75 / 100`, std::int64_t, then stored as the corpse's experience
    return told * 75 // 100 if told >= 0 else -((-told * 75) // 100)


def main():
    cmd = sys.argv[1]
    if cmd == "gen":
        for i, t in enumerate(gen(int(sys.argv[2]), int(sys.argv[3]))): print(i, t)
        return
    cases = [tuple(map(int, l.split())) for l in open(sys.argv[2]) if l.strip()]
    if cmd == "game":
        s = Slice()
        for i, t in cases: print(i, t, s.run(t))
    elif cmd == "d2d":
        for i, t in cases: print(i, t, d2d_rule(t) & 0xFFFFFFFF)
    else:
        raise SystemExit("cmd: gen | game | d2d")


if __name__ == "__main__":
    main()
