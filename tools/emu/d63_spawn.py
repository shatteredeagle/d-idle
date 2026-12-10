# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp63: Radament as the game makes him: FUN_005a49b0 (the super unique spawn, super unique index 10) in a fresh booted
game per difficulty with Sewers level 3 up, then the unit's own stats read with FUN_00625480 and the monster data flags
(+0x16), the unique mods (+0x1c) and the super unique index (+0x26). Also the plain FUN_00555230 spawn for comparison.
The extra mods of Nightmare / Hell depend on the game's RNG (the seeds below).
    python3 d63_spawn.py
"""
import os
import sys

EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU)
os.chdir(EMU)
import drlg  # noqa: E402
import monsters  # noqa: E402


def read(e, u):
    st = lambda s: e.call(0x625480, u, s, 0)
    d = e.r32(u + 0x14)
    return (f"class {e.r32(u + 4)} level {st(0x0C)} maxhp {st(7) >> 8} def {st(0x1F)} res fire {st(0x27)} cold {st(0x2B)} ltng {st(0x29)} "
            f"poison {st(0x2D)} flags16 {e.r16(d + 0x16):#x} mods {[b for b in e.read(d + 0x1C, 9) if b]} superidx {e.r16(d + 0x26)}")


def main():
    e = drlg.boot()
    for diff, seed in [(0, 3)] + [(d, sd) for d in (1, 2) for sd in (3, 4, 5, 6)]:
        g = monsters.new_game(e, seed, diff)
        act = monsters.act_of(e, g, 49, 1)
        lvl = drlg.find_level(e, e.r32(act + 0x48), 49)
        drlg.bring_up(e, lvl, seed, "list")
        r1 = e.call(0x61A180, act)
        c = e.r32(r1 + 0x20)
        x0, y0, w, h = (e.s32(c + 4 * i) for i in range(4))
        plain = e.call(0x555230, x0 + w // 2 - 20, y0 + h // 2, g, r1, 1, 1, 0, ecx=1, edx=229)
        sup = e.call(0x5A49B0, x0 + w // 2, y0 + h // 2, 10, ecx=g, edx=r1)
        print(f"diff {diff} seed {seed} plain  {read(e, plain)}")
        print(f"diff {diff} seed {seed} super  {read(e, sup) if sup else 'refused (once per game)'}")


if __name__ == "__main__":
    main()
