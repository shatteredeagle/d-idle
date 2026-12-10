# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp72: three Act 5 gates run from game.exe's real entries on the decomp62 rig (fake player data and rooms, game.exe's
own code native). Never runs a game.

    D62_EMU=$EMU $PY d72_gates.py --exe $GAMEEXE b1 | b2 | credit

  b1      FUN_005b5880 = OperateFn 73 (object 566 "Harrogath", Tyrael's portal): who may click it, what it writes, where it warps
  b2      FUN_0058d400 = OperateFn 66 (object 547, the Arreat Summit stairs): the record-0x23 gate and the two-click flow
  credit  the Ancients' last death, driven from the monster-died event FUN_00543a30 -> the record slot FUN_0058c9a0, then
          the per-player callbacks FUN_0058c7e0 / FUN_0058c780: who gets quest word 0x27 bits 0 and 13 (and who bit 14)

Hooked (infrastructure, not the claim): bit test / set 0x65c310 / 0x65c360, unit -> player data 0x6221a0, room / level of a
unit 0x620bb0 / 0x61a1b0, stat read 0x6253b0, the sends (cinematic 0x53d940, message 0x553380, log 0x545920), the warp
0x54b830, event add 0x5417d0, mode set 0x624690, party walk 0x540510 (logged, not run). Native: the act table 0x6427f0, the
record lookup 0x543640, the per-player walk 0x5537d0, the death dispatcher 0x543a30.
"""
import argparse
import itertools
import os
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
os.environ.setdefault("D62_EMU", str(Path.home() / "d2d-lab/emu/upstream/tools/emu"))
import d62_mephisto_death as d62  # noqa: E402  (chdirs into the emulator checkout)
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX, UC_X86_REG_ESI  # noqa: E402

FORTRESS, STEPPES, SUMMIT, HARROGATH, DURANCE3, TOWN1 = 103, 104, 120, 109, 102, 1


class Rig(d62.Rig):
    def __init__(self, exe):
        super().__init__(exe)
        e = self.e
        self.stats = {}
        e.hook(0x6253B0, lambda c: self.stats.get((c.arg(0), c.arg(1)), 0), 3)
        e.hook(0x54B830, lambda c: self.rec("warp", c.arg(0), c.arg(1)), 2)
        e.hook(0x5455B0, lambda c: 0, 0)
        e.hook(0x5B4FF0, lambda c: self.rec("tail"), 2)
        e.hook(0x53D710, lambda c: 0, 0)
        e.hook(0x53D940, lambda c: self.rec("cinematic", c.mu.reg_read(UC_X86_REG_EDX) & 0xFF), 0)
        e.hook(0x535060, lambda c: 0, 0)
        e.hook(0x554190, lambda c: 0, 1)
        e.hook(0x59D9D0, lambda c: self.rec("tile_use"), 0)
        e.hook(0x61AED0, lambda c: self.rec("roomflag", c.arg(1)), 2)
        e.hook(0x58C8D0, lambda c: self.rec("ancient_msg"), 1)
        e.hook(0x58C5C0, lambda c: self.rec("xp", c.mu.reg_read(UC_X86_REG_ESI)), 1)
        e.hook(0x540510, lambda c: self.rec("partycb", c.arg(1)), 2)
        e.hook(0x544350, lambda c: self.rec("state", c.mu.reg_read(UC_X86_REG_EDX) & 0xFF), 2)
        e.hook(0x543F10, lambda c: self.rec("timer", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        self.warn = []

    def msgs(self):
        return [x[1] for x in self.log if x[0] == "cue"]

    def kinds(self, k):
        return [x[1:] for x in self.log if x[0] == k]


def bits_of(rig, u, diff, word):
    return tuple(b for b in range(16) if rig.has(u, diff, word, b))


def b1(exe):
    """Object 566 click. A case: expansion, level, difficulty, bits in word 0x1a and word 0x1c."""
    print("# b1: FUN_005b5880 from its entry; line: exp level diff w1a w1c | warp cinematic msg w1c_after")
    bad = 0
    for exp, lvl, diff, w1a, w1c in itertools.product(
            (1, 0), (FORTRESS, STEPPES, DURANCE3, HARROGATH, TOWN1), (0, 1, 2),
            ((), (0,), (13,), (9,), (1,), (0, 13), (12,), (14,)), ((), (0, 13))):
        rig = Rig(exe)
        e = rig.e
        e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
        e.w32(rig.game + 0x70, exp)
        flags = {diff: [(0x1A, b) for b in w1a] + [(0x1C, b) for b in w1c]}
        if diff == 2 and w1a:      # the same bits in another difficulty must not count
            flags[0] = [(0x1A, 0)]
        p = rig.player(1, lvl, diff, flags=flags)
        ctx = e.alloc(0x20)
        e.w32(ctx, rig.game)
        e.w32(ctx + 8, p)
        e.call(0x5B5880, ecx=ctx, limit=400000)
        warp = rig.kinds("warp")
        cin = rig.kinds("cinematic")
        got = bool(warp)
        act4 = lvl in (FORTRESS, STEPPES)
        want = bool(exp and (0 in w1a or 13 in w1a) and act4)
        if got != want:
            bad += 1
        print(f"exp{exp} lvl{lvl} d{diff} w1a{list(w1a)} w1c{list(w1c)} | warp {[(hex(w[0]), w[1]) for w in warp]} cin {[c[0] for c in cin]} "
              f"msg {rig.msgs()} w1c_after {list(bits_of(rig, p, diff, 0x1C))} {'' if got == want else 'MISMATCH vs rule'}")
    print(f"# rule: warp iff expansion and (bit 0 or 13 of word 0x1a in this difficulty) and level in Act 4 (act index 3); mismatches {bad}")


def mkrec(rig, rid, word, open_=1, won=0, fighting=0, heard=0, awake=0, portals=0, alive=1, statue_ptrs=True):
    e = rig.e
    r = e.alloc(0x100)
    d = e.alloc(0x100)
    e.w32(r, rid)
    e.w32(r + 4, rig.game)
    e.mu.mem_write(r + 9, bytes([open_]))
    e.mu.mem_write(r + 0xA, bytes([1]))       # active: the death dispatcher skips a record without it
    e.w32(r + 0x18, d)
    e.w32(r + 0xE0, word)
    e.w32(r + 0xDC, 50 << 8)
    e.mu.mem_write(d + 0, bytes([won]))
    e.mu.mem_write(d + 0x10, bytes([awake]))
    e.mu.mem_write(d + 0x11, bytes([heard]))
    e.w32(d + 0xC, portals)
    e.w32(d + 0x44, alive)
    e.mu.mem_write(d + 0x48, bytes([fighting]))
    if statue_ptrs:
        for off in (0x14, 0x18, 0x1C):
            e.w32(d + off, e.alloc(0x20))
    ql = e.r32(rig.game + 0x10F4)
    e.w32(ql, r)
    e.w32(ql + 8, 1)
    return r, d


def b2(exe):
    print("# b2: FUN_0058d400 from its entry; line: word27 open won fighting mode | msg mode_set event roomflag tile_use")
    bad = 0
    for w27, open_, won, fight, mode in itertools.product(
            ((), (0,), (1,), (13,), (14,), (0, 13)), (1, 0), (0, 1), (0, 1), (0, 1, 2)):
        rig = Rig(exe)
        e = rig.e
        p = rig.player(1, SUMMIT, 0, flags={0: [(0x27, b) for b in w27]})
        rec, d = mkrec(rig, 0x23, 0x27, open_=open_, won=won, fighting=fight)
        obj = e.alloc(0x100)
        e.w32(obj, 2)
        e.w32(obj + 4, 547)
        e.w32(obj + 0x10, mode)
        e.w32(obj + 0xC, 0x555)
        rig.room_of[obj] = rig.handle()
        rig.level_of[rig.room_of[obj]] = SUMMIT
        ctx = e.alloc(0x20)
        e.w32(ctx, rig.game)
        e.w32(ctx + 4, obj)
        e.w32(ctx + 8, p)
        e.w32(ctx + 0x10, 547)
        e.call(0x58D400, ecx=ctx, limit=200000)
        msg = rig.msgs()
        modes = rig.kinds("mode")
        ev = rig.kinds("event")
        rf = rig.kinds("roomflag")
        tu = rig.kinds("tile_use")
        # the rule read from the disassembly: word bit 0 or 1; if open then won; if fighting then won; then by mode
        word_ok = 0 in w27 or 1 in w27
        gate_ok = word_ok and (not open_ or won) and (not fight or won)
        want_act = "refuse" if not gate_ok else {0: "mode1", 1: "none", 2: "tile_use"}[mode]
        got_act = "refuse" if msg else ("mode1" if modes else ("tile_use" if tu else "none"))
        if got_act != want_act:
            bad += 1
        print(f"w27{list(w27)} open{open_} won{won} fight{fight} mode{mode} | msg {msg} mode_set {[m[1] for m in modes]} "
              f"event {len(ev)} roomflag {[r[0] for r in rf]} tile_use {len(tu)} -> {got_act}{'' if got_act == want_act else ' MISMATCH vs rule'}")
    print(f"# rule: refuse (message 0x13) unless word bit 0 or 1; when the record is open and when a fight is on the stairs need the "
          f"won flag; mode 0 click makes mode 1 + a timed event + room flag 0; mode 1 nothing; mode 2 click uses the room's warp tiles "
          f"+ room flag 1; mismatches {bad}")


def credit(exe, full=False):
    print("# credit: death of an Ancient (class 540..542) as the last one, through FUN_00543a30 -> FUN_0058c9a0")
    CLS = 540
    bad = 0
    cases = []
    for diff in (0, 1, 2):
        need = 20 * (diff + 1)
        for kl in (need - 1, need):
            cases.append(("killer on the Summit", diff, kl, SUMMIT, (), []))
        cases.append(("killer already has bit 0", diff, need, SUMMIT, (0,), []))
        cases.append(("killer in Harrogath (far)", diff, need, HARROGATH, (), []))
        for ol, lv in ((need, SUMMIT), (need - 1, SUMMIT), (need, HARROGATH), (need, 118)):
            cases.append((f"second player clvl {ol} level {lv}", diff, need, SUMMIT, (), [(ol, lv)]))
    gates = ((0, 1, 1, 1, 1),) if not full else ((0, 1, 1, 1, 1), (1, 1, 1, 1, 1), (0, 2, 1, 1, 1), (0, 1, 0, 1, 1), (0, 1, 1, 0, 1), (0, 1, 1, 1, 0))
    for name, diff, kl, klevel, kbits, others in cases:
        for portals, alive, open_, heard, awake in gates:
            rig = Rig(exe)
            e = rig.e
            e.mu.mem_write(rig.game + 0x6D, bytes([diff]))
            killer = rig.player(1, klevel, diff, flags={diff: [(0x27, b) for b in kbits]})
            rig.stats[(killer, 0xC)] = kl
            people = [killer]
            for i, (ol, lv) in enumerate(others):
                u = rig.player(2 + i, lv, diff, flags={})
                rig.stats[(u, 0xC)] = ol
                people.append(u)
            rig.link_players(people)
            rec, d = mkrec(rig, 0x23, 0x27, open_=open_, heard=heard, awake=awake, portals=portals, alive=alive)
            e.w32(rec + 0xC0, 0x58C9A0)
            mon = rig.monster(rec, cls=CLS)
            e.call(d62.DEATH, killer, ecx=rig.game, edx=mon, limit=400000)
            kb = bits_of(rig, killer, diff, 0x27)
            ob = [bits_of(rig, u, diff, 0x27) for u in people[1:]]
            xp = [x[1] for x in rig.log if x[0] == "xp"]
            need = 20 * (diff + 1)
            normal = (portals, alive, open_, heard, awake) == (0, 1, 1, 1, 1)
            if not normal:
                want_k, want_o = tuple(kbits), [() for _ in others]
            else:
                want_k = tuple(sorted(set(kbits) | ({0, 13} if kl >= need and 0 not in kbits else ({14} if not kbits else set()))))
                want_o = [(0, 13) if (ol >= need and lv == SUMMIT) else (14,) for ol, lv in others]
            ok = kb == want_k and [tuple(b) for b in ob] == want_o
            bad += 0 if ok else 1
            print(f"d{diff} {name} gate(portals,alive,open,heard,awake)={(portals, alive, open_, heard, awake)}: killer clvl {kl} bits {list(kb)} "
                  f"xp {len(xp)} others {[list(b) for b in ob]} partycb {len(rig.kinds('partycb'))}{'' if ok else ' MISMATCH vs rule'}")
    print("# rule (read from the disassembly): last Ancient, record open, heard and awake, no town portal open: killer clvl >= 20 x (difficulty + 1) "
          "and bit 0 clear -> bits 0 and 13 + experience; then every player: level 120 and clvl >= 20 x (difficulty + 1) and bit 0 clear -> 0 and 13; "
          f"a player with neither bit 0 nor 13 gets bit 14; mismatches {bad}")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--exe", type=Path, required=True)
    ap.add_argument("what", choices=("b1", "b2", "credit"))
    a = ap.parse_args()
    if a.what == "credit":
        credit(str(a.exe), full=True)
    else:
        {"b1": b1, "b2": b2}[a.what](str(a.exe))


if __name__ == "__main__":
    main()
