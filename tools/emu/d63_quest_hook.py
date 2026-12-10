# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp63: Radament's think-time quest hook FUN_00599420 (called at the top of the Greater Mummy think for class 229),
run natively in a booted game with the real quest record 8 (Radament's Lair), the real Sewers level 3 (id 49) and a real
Radament unit made by FUN_00555230. Real entry rule: the call is run as the think makes it (ecx = game, edx = unit).
Hooked only for recording: FUN_00544350 (set state + log), FUN_00544300 (timer), FUN_005537d0 (per-player walk).
Prints one line per (state, log +0xb, open +9) start: the record bytes before and after and what was called.
    python3 d63_quest_hook.py
"""
import os
import sys

EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU)
os.chdir(EMU)
import drlg  # noqa: E402
import monsters  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

HOOK = 0x599420


def main():
    e = drlg.boot()
    g = monsters.new_game(e, 3, 0)
    act = monsters.act_of(e, g, 49, 1)
    lvl = drlg.find_level(e, e.r32(act + 0x48), 49)
    drlg.bring_up(e, lvl, 3, "list")
    r1 = e.call(0x61A180, act)
    c = e.r32(r1 + 0x20)
    x0, y0, w, h = (e.s32(c + 4 * i) for i in range(4))
    unit = e.call(0x555230, x0 + w // 2, y0 + h // 2, g, r1, 1, 1, 0, ecx=1, edx=229)
    level = e.call(0x61A1B0, e.call(0x620BB0, unit))
    print(f"# unit {unit:#x} class {e.r32(unit + 4)} level {level} (0x31 = {0x31})")
    rec = e.call(0x543640, ecx=g, edx=8)
    calls = []
    e.hook(0x544350, lambda m: calls.append(("set_state", m.mu.reg_read(UC_X86_REG_EDX), m.arg(0), m.arg(1))) or 0, 2)
    e.hook(0x544300, lambda m: calls.append(("timer", m.mu.reg_read(UC_X86_REG_EDX), m.arg(0), m.arg(2))) or 0, 3)
    e.hook(0x5537D0, lambda m: calls.append(("players", hex(m.arg(1)))) or 0, 2)

    def snap():
        sub = e.r32(rec + 0x18)
        return dict(open=e.read(rec + 9, 1)[0], logb=e.read(rec + 0xB, 1)[0], state=e.read(rec + 0xC, 1)[0], f14=e.read(rec + 0x14, 1)[0],
                    a8=e.r32(rec + 0xA8), sub9=e.read(sub + 9, 1)[0])

    for opn in (1, 0):
        for state in range(0, 6):
            for logb in (0, 1, 2, 3):
                e.mu.mem_write(rec + 9, bytes([opn]))
                e.mu.mem_write(rec + 0xB, bytes([logb]))
                e.mu.mem_write(rec + 0xC, bytes([state]))
                e.mu.mem_write(rec + 0x14, bytes([7]))
                e.w32(rec + 0xA8, 5)
                sub = e.r32(rec + 0x18)
                e.mu.mem_write(sub + 9, bytes([0]))
                calls.clear()
                before = snap()
                e.call(HOOK, ecx=g, edx=unit)
                after = snap()
                print(f"open{opn} state{state} logb{logb} | before {before} | after {after} | calls {calls}")


if __name__ == "__main__":
    main()
