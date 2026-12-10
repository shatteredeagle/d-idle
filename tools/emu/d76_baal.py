# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp76: Baal's death (Eve of Destruction) from game.exe's real entries on the decomp62 rig. Never runs a game.

    D62_EMU=$EMU $PY d76_baal.py --exe $GAMEEXE kill | init

  kill  FUN_00543a30 (the monster-died event) -> the quest record's +0xc0 slot FUN_0058df20 -> the per-player walk
        FUN_005537d0 and the callbacks FUN_0058dea0 / 58dd90 / 58dde0 / 58de30, FUN_0058dd30 (bits 13 and 0 and the
        progression write FUN_00538680 on the player's header word), FUN_0058dc60 (the party callback, run natively after
        its recorded call). The record's slot table is built by its own init FUN_0058e500 (not written by hand).
  init  the Eve record's slots 0xd4 (join) and 0xd8 (leave) run natively.

Native: all of the above, the bit test / set 0x65c310 / 0x65c360 are the rig's python bit table (not the claim), the
progression writer FUN_00538680 and the header lookup FUN_005531c0 run natively on a fake 'char info' block whose word at
+0xa is the d2s status byte (0x24) in its low byte and the progression byte (0x25) in its high byte.
Hooked, recorded: log 0x545760/0x544300/0x545920, save 0x52e2a0, gold pile 0x55b030, missile 0x56ede0, rand 0x4bc500
(returns the range minimum so the range is read back), seed 0x5438b0.
"""
import argparse
import itertools
import os
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
os.environ.setdefault("D62_EMU", str(Path.home() / "d2d-lab/emu/upstream/tools/emu"))
import d62_mephisto_death as d62  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

CHAMBER, THRONE, HARROGATH, ACT5_OTHER, TOWN1, SUMMIT = 132, 131, 109, 118, 1, 120
EXPANSION = 0x20


def shim_native(native):
    """make emu.Emu.hook skip the given addresses during Rig.__init__ (they stay game.exe's own code)"""
    orig = d62.emu.Emu.hook

    def hook(self, addr, fn, n):
        if addr in native:
            return
        orig(self, addr, fn, n)
    d62.emu.Emu.hook = hook
    return orig


class Rig(d62.Rig):
    def __init__(self, exe):
        orig = shim_native({0x5531C0, 0x538680})
        try:
            super().__init__(exe)
        finally:
            d62.emu.Emu.hook = orig
        e = self.e
        self.gold = []
        self.seed = e.alloc(16)
        e.hook(0x544300, lambda c: self.rec("rlog", c.mu.reg_read(UC_X86_REG_EDX)), 3)
        e.hook(0x545990, lambda c: self.rec("pilelog", c.arg(0)), 1)
        e.hook(0x5438B0, lambda c: self.seed, 0)
        e.hook(0x4BC500, lambda c: self.rand(c), 1)
        e.hook(0x55B030, lambda c: self.rec("pile", c.arg(0)), 1)
        e.hook(0x52E2A0, lambda c: self.rec("save"), 0)
        e.hook(0x56EDE0, lambda c: self.rec("missile", c.arg(2)), 5)
        e.hook(0x61AED0, lambda c: 0, 2)
        e.hook(0x53D710, lambda c: self.rec("sendpkt", e.read(c.mu.reg_read(UC_X86_REG_EDX), 3)), 0)
        e.hook(0x648900, lambda c: 0, 1)
        e.hook(0x6488C0, lambda c: 0, 1)
        self.chars = {}

    def rand(self, c):
        lo = c.mu.reg_read(UC_X86_REG_EDX)
        hi = c.arg(0)
        self.rec("range", lo, hi)
        return lo

    def player(self, pid, level, diff, bits=(), flags=None, status=EXPANSION, prog=0):
        u = super().player(pid, level, diff, bits, flags)
        e = self.e
        pd2 = e.alloc(0x100)
        e.mu.mem_write(pd2, bytes(e.read(self.pdata[u], 0x40)))
        ch = e.alloc(0x40)
        e.mu.mem_write(ch + 0xA, bytes([status, prog]))
        e.w32(pd2 + 0x9C, ch)
        self.pdata[u] = pd2
        self.chars[u] = ch
        return u

    def progression(self, u):
        return self.e.read(self.chars[u] + 0xB, 1)[0]

    def status(self, u):
        return self.e.read(self.chars[u] + 0xA, 1)[0]


def eve_record(rig, open_=1):
    e = rig.e
    r = e.alloc(0x100)
    d = e.alloc(0x100)
    e.w32(r, 0x24)
    e.w32(r + 4, rig.game)
    e.mu.mem_write(r + 9, bytes([open_]))
    e.mu.mem_write(r + 0xA, bytes([1]))
    e.mu.mem_write(r + 0xC, bytes([2]))
    e.w32(r + 0x18, d)
    e.w32(r + 0xE0, 0x28)
    ql = e.r32(rig.game + 0x10F4)
    e.w32(ql, r)
    e.w32(ql + 8, 1)
    e.call(0x58E500, ecx=r, limit=100000)          # the record's own init: fills the slot table (+0xc0 = FUN_0058df20)
    e.w32(r + 0xE0, 0x28)
    return r, d


def bitsof(rig, u, diff, word=0x28):
    return tuple(b for b in range(16) if rig.has(u, diff, word, b))


def kill(exe, full=True):
    print("# kill: Baal (class 544) dies through FUN_00543a30 -> record 0x24 slot +0xc0 = FUN_0058df20 (set by the record init FUN_0058e500)")
    bad = 0
    n = 0
    for diff in (0, 1, 2):
        for status in (EXPANSION, 0):
            for prog0 in sorted({0, 4, 5 * diff, 5 * diff + 4, 5 * (diff + 1), 5 * (diff + 2), 15, 20}):
                cases = []
                # (name, killer(level, bits), others [(level, bits, status)], gates)
                cases.append(("killer in Chamber", (CHAMBER, ()), []))
                cases.append(("killer on throne level", (THRONE, ()), []))
                cases.append(("killer in Harrogath", (HARROGATH, ()), []))
                cases.append(("killer in Chamber, bit 0 already", (CHAMBER, (0,)), []))
                cases.append(("killer in Chamber, bit 1 already", (CHAMBER, (1,)), []))
                cases.append(("killer chamber, other chamber / throne / town", (CHAMBER, ()), [(CHAMBER, ()), (THRONE, ()), (TOWN1, ())]))
                if prog0 not in (0, 4, 20) and not full:
                    continue
                for name, (kl, kb), others in cases:
                    for open_ in ((1, 0) if prog0 == 0 else (1,)):
                        rig = Rig(exe)
                        e = rig.e
                        e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
                        e.mu.mem_write(rig.game + 0x70, bytes([1]))          # expansion game (the byte the rig's other gates read)
                        killer = rig.player(1, kl, diff, flags={diff: [(0x28, b) for b in kb]}, status=status, prog=prog0)
                        people = [killer]
                        for i, (lv, bb) in enumerate(others):
                            people.append(rig.player(2 + i, lv, diff, flags={diff: [(0x28, b) for b in bb]}, status=status, prog=prog0))
                        rig.link_players(people)
                        rec, data = eve_record(rig, open_)
                        mon = rig.monster(rec, cls=544)
                        e.call(d62.DEATH, killer, ecx=rig.game, edx=mon, limit=600000)
                        kbits = bitsof(rig, killer, diff)
                        obits = [bitsof(rig, u, diff) for u in people[1:]]
                        prog = [rig.progression(u) for u in people]
                        piles = [x[1] for x in rig.log if x[0] == "pile"]
                        rng = [x[1:] for x in rig.log if x[0] == "range"]
                        saves = len([x for x in rig.log if x[0] == "save"])
                        state = e.read(rec + 0xC, 1)[0]
                        # the rule, written from the disassembly BEFORE the run (decomp76 section 2)
                        per = 5 if status & EXPANSION else 4
                        goal = per * diff + 5
                        def after_prog(p0):
                            return goal if goal >= p0 else p0
                        def judge(lv, bb, p0):
                            """(bits after, progression after, credited) for one player, from the disassembly"""
                            if not open_ or 0 in bb:
                                return tuple(bb), p0, False
                            if lv == CHAMBER and 1 not in bb:
                                return tuple(sorted(set(bb) | {0, 13})), after_prog(p0), True
                            return tuple(sorted(set(bb) | {14})), p0, False
                        want = [judge(kl, kb, prog0)] + [judge(lv, bb, prog0) for lv, bb in others]
                        want_k, want_o = want[0][0], [w[0] for w in want[1:]]
                        want_p = [w[1] for w in want]
                        n_in = sum(1 for w in want if w[2])
                        want_piles = [None] * n_in if (open_ and 0 not in kb) else []
                        ok = (kbits == want_k and [tuple(x) for x in obits] == want_o and prog == want_p
                              and len(piles) == len(want_piles) and state == (5 if open_ else 0) and saves == (1 if open_ else 0))
                        n += 1
                        bad += 0 if ok else 1
                        print(f"d{diff} status {status:#04x} prog {prog0:2d} open {open_} {name}: killer bits {list(kbits)} others {[list(b) for b in obits]} "
                              f"progression {prog} piles {len(piles)} range {rng[:1]} saves {saves} state {state}{'' if ok else ' MISMATCH vs rule'}")
    print(f"# rule (from the disassembly): expansion factor (status bit 0x20 ? 5 : 4); a player IN level 132 without bit 0/1 of word 0x28 gets bits 13 and 0 and progression = max(progression, factor x difficulty + 5); "
          f"others (any level) without bit 0/1 get bit 14; a first killer (bit 0 clear) triggers one gold pile per credited player and the save; cases {n}, mismatches {bad}")


def party(exe):
    print("# party callback FUN_0058dc60 (the 0x58dd90 slot walks the party, here run natively on each member)")
    bad = 0
    for diff in (0, 1, 2):
        for lv in (CHAMBER, THRONE, HARROGATH, SUMMIT, ACT5_OTHER, TOWN1, 0x66):
            for kb in ((), (0,), (1,)):
                rig = Rig(exe)
                e = rig.e
                e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
                killer = rig.player(1, CHAMBER, diff, flags={diff: [(0x28, 13)]})
                m = rig.player(2, lv, diff, flags={diff: [(0x28, b) for b in kb]}, prog=0)
                rig.link_players([killer, m])
                e.call(0x58DC60, m, ecx=rig.game, edx=m, limit=100000)
                bits = bitsof(rig, m, diff)
                act5 = lv in (CHAMBER, THRONE, HARROGATH, SUMMIT, ACT5_OTHER)
                want = tuple(sorted(set(kb) | {0, 13})) if (act5 and not kb) else tuple(kb)
                ok = bits == want and rig.progression(m) == (5 * diff + 5 if (act5 and not kb) else 0)
                bad += 0 if ok else 1
                print(f"d{diff} member in level {lv} bits before {list(kb)}: after {list(bits)} progression {rig.progression(m)}{'' if ok else ' MISMATCH vs rule'}")
    print(f"# rule: a member in an Act 5 level (act index 4) with neither bit 0 nor 1 gets 13 and 0 and the progression write; mismatches {bad}")


def join(exe):
    print("# join / leave slots of the Eve record: FUN_0058e430 (+0xd4) and FUN_0058e3f0 (+0xd8), native")
    bad = 0
    for diff in (0, 1, 2):
        for word in (0, 1, 0x8000, 0x8001, 0x2001, 2, 8, 0x2000, 0x4000):
            for prog0 in (0, 5 * diff, 5 * (diff + 1)):
                rig = Rig(exe)
                e = rig.e
                e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
                bits = [(0x28, b) for b in range(16) if word >> b & 1]
                p = rig.player(1, TOWN1, diff, flags={diff: bits}, prog=prog0)
                rig.link_players([p])
                rec, _ = eve_record(rig)
                ev = e.alloc(0x40)
                e.w32(ev, rig.game)
                e.w32(ev + 0xC, p)
                e.call(0x58E430, ecx=rec, edx=ev, limit=100000)
                jb = bitsof(rig, p, diff)
                jp = rig.progression(p)
                e.call(0x58E3F0, ecx=rec, edx=ev, limit=100000)
                lb = bitsof(rig, p, diff)
                print(f"d{diff} word {word:#06x} prog {prog0:2d}: after join bits {list(jb)} progression {jp}; after leave bits {list(lb)}; "
                      f"record state {e.read(rec + 0xC, 1)[0]} flag +0xb {e.read(rec + 0xB, 1)[0]}")
    print("# (no rule asserted: this section reports what the game's own join slots do)")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--exe", type=Path, required=True)
    ap.add_argument("what", choices=("kill", "party", "join"))
    a = ap.parse_args()
    {"kill": kill, "party": party, "join": join}[a.what](str(a.exe))


if __name__ == "__main__":
    main()
