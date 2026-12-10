# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp72: the Throne of Destruction's Baal think (MonAI 134, FUN_005ef320) run from its entry in a booted game with the
real Throne level (131), a real Baal unit (class 543, FUN_00555230) and real filler monsters, the way decomp63 did Radament.
Never runs a game. Real entry rule (decomp58c): the think is called as its dispatcher does (ecx = game, edx = the unit, one
stack argument: the AI parameter block {+0 control, +8 target, +0x1c MonStats row}); the control block holds +0x14 waves
sent, +0x18 flags, +0x1c next frame.

    . $D2_EMU_DIR/env.sh; $PY d72_throne.py

Native: FUN_005ef320 and everything it calls except the acts. Hooked (recorded, not the claim): FUN_005dead0 (cast a skill),
FUN_005de080 (stand), FUN_00574370 (change the unit's class), FUN_005b0e00, FUN_00541860, FUN_00639db0, FUN_006251f0 (the
bookkeeping after the class change). Line: `case | first act, ctl waves, flags, next frame`.
"""
import os
import sys

EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU)
os.chdir(EMU)
import drlg  # noqa: E402
import monsters  # noqa: E402
from unicorn.x86_const import UC_X86_REG_EDX  # noqa: E402

THINK = 0x5EF320
BAAL = 543
FILLER = 229          # any hostile monster class; its alignment is what FUN_006259b0 reads (stat 0xac), set below


def main():
    e = drlg.boot()
    seed, diff = 3, 0
    g = monsters.new_game(e, seed, diff)
    act = monsters.act_of(e, g, 131, 4)
    lvl = drlg.find_level(e, e.r32(act + 0x48), 131)
    drlg.bring_up(e, lvl, seed, "list")
    r1 = e.call(0x61A180, act)
    c = e.r32(r1 + 0x20)
    x0, y0, w, h = (e.s32(c + 4 * i) for i in range(4))
    cx, cy = x0 + w // 2, y0 + h // 2
    print(f"# throne room {x0},{y0} {w}x{h}; Baal at {cx},{cy}")
    acts = []

    def rec(name, *regs):
        def f(m):
            acts.append((name,) + tuple(m.arg(i) for i in regs))
            return 0
        return f

    e.hook(0x5DEAD0, rec("skill", 1), 5)
    e.hook(0x5DE080, rec("stand", 0), 1)
    e.hook(0x574370, rec("convert", 0), 2)
    e.hook(0x5B0E00, lambda m: 0, 2)
    e.hook(0x541860, lambda m: 0, 1)
    e.hook(0x639DB0, lambda m: 0, 3)
    e.hook(0x6251F0, lambda m: 0, 5)
    baal = e.call(0x555230, cx, cy, g, r1, 1, 1, 0, ecx=1, edx=BAAL)
    target = e.call(0x555230, cx - 8, cy, g, r1, 1, 1, 0, ecx=1, edx=FILLER)
    row = e.r32(e.r32(0x744304) + 0xA78) + BAAL * 0x1A8
    print(f"# baal {baal:#x} class {e.r32(baal + 4)}; row aip1 {[(lambda v: v - 65536 if v > 32767 else v)(e.r16(row + 0x56 + 2 * d)) for d in range(3)]} skill1 {e.r16(row + 0x170)}")
    ctl = e.alloc(0x40)
    params = e.alloc(0x40)
    e.w32(params, ctl)
    e.w32(params + 8, target)
    e.w32(params + 0x1C, row)
    fillers = []

    def place(dx, dy, mode=1, align=0, flagc6=0):
        u = e.call(0x555230, cx + dx, cy + dy, g, r1, 1, 1, 0, ecx=1, edx=FILLER)
        e.w32(u + 0x10, mode)
        e.mu.mem_write(u + 0xC6, bytes([flagc6]))
        cur = e.call(0x625480, u, 0xAC, 0)
        e.call(0x6272B0, u, 0xAC, (align - cur) & 0xFFFFFFFF, 0)    # stat 0xac = alignment (0 monsters, 1 players and mercs, 2 neutral)
        fillers.append(u)
        return u

    def run(label, waves, flags, nxt, frame=1000):
        e.w32(g + 0xA8, frame)
        e.w32(ctl + 0x14, waves)
        e.w32(ctl + 0x18, flags)
        e.w32(ctl + 0x1C, nxt)
        acts.clear()
        e.call(THINK, params, ecx=g, edx=baal, limit=2000000)
        print(f"{label} | {acts} waves {e.r32(ctl + 0x14)} flags {e.r32(ctl + 0x18):#x} next {e.r32(ctl + 0x1C)}")

    # a. no other monster: the three acts by (waves, flags)
    for waves, flags in ((0, 0), (0, 1), (4, 1), (5, 1), (5, 0)):
        run(f"alone waves{waves} flags{flags}", waves, flags, 1000)
    run("alone, next frame in the future", 0, 1, 1100)
    run("alone, next frame 0", 0, 1, 0)
    # b. one filler, flags 1 and waves 0: where does the count flip
    for axis, pts in (("dx", [(d, 0) for d in range(55, 70)]), ("dy", [(0, d) for d in range(55, 70)]),
                      ("diag", [(d, d) for d in range(38, 48)])):
        for dx, dy in pts:
            place(dx, dy)
            run(f"filler {axis} ({dx},{dy})", 0, 1, 1000)
            e.w32(fillers[-1] + 0x10, 12)        # dead: out of the next case
    # c. what kind of unit counts (all at 10 subtiles)
    for name, kw in (("alive, alignment 0", {}), ("alive, alignment 1", {"align": 1}), ("alive, alignment 2", {"align": 2}),
                     ("mode 12 (dead)", {"mode": 12}), ("mode 0 (death)", {"mode": 0}), ("flag c6 bit 0", {"flagc6": 1}),
                     ("mode 8 (attack)", {"mode": 8})):
        u = place(10, 0, **kw)
        run(f"filler {name}", 0, 1, 1000)
        e.w32(u + 0x10, 12)


if __name__ == "__main__":
    main()
