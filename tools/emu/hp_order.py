# SPDX-License-Identifier: GPL-3.0-or-later
"""HIREPACK: when game.exe rolls Asheara's hire list against the vendor stocks (V run, game.exe's own code).

    uv run python hp_order.py <first>-<last> [game|d2d]

Per seed, three (clvl, difficulty) jobs and four second-vendor cases (0 none, Hratli 6, Alkor 7, Ormus 8), all act 3:
  game  FUN_00578b30 (npc, 0) for Asheara (class 0xfc), then for the second vendor: game.exe's own order.
  d2d   what d2d does today (V read, components/game/world/commands.cpp OpenTrade / OpenHire): Asheara's stock
        (FUN_00576980), the second vendor's stock, then the list (FUN_00576070) at the hire open.
One line per job: seed, the second vendor's asks, Asheara's list (name seed offered), the proxy seed after.
"""
import struct
import sys

from unicorn.x86_const import UC_X86_REG_EDX, UC_X86_REG_ESP

import drlg
import store

ASHEARA = 0xfc
VENDOR_CLASS = {6: 0xfd, 7: 0xfe, 8: 0xff, 10: ASHEARA}
JOBS = ((30, 0), (60, 1), (85, 2))
NAMES = 21


def run(e, index, mode):
    s = index * 0x9e3779b1 & 0xffffffff
    g, proxy, player, scratch, ptr = (e.alloc(n) for n in (0x2000, 0x40, 0x200, 0x40, 0x20))
    e.w32(g + 0x1d24, proxy)
    recs = {c: e.alloc(0x80) for c in VENDOR_CLASS.values()}
    npcs = {}
    for c in recs:
        n = e.alloc(0x200)
        e.mu.mem_write(n + 0x78, struct.pack("<H", 101)); e.w32(n + 0x70, 1); e.w32(n + 4, c); e.w32(n + 0xc, 0x1000 + c)
        npcs[c] = n
    by_npc = {n: c for c, n in npcs.items()}
    out, asks, clvl = [], [], [1]
    def make(_e):
        sp = e.mu.reg_read(UC_X86_REG_ESP)
        asks.append(f"{store.code_of(e.mu.reg_read(UC_X86_REG_EDX))}:{e.r32(sp + 12)}@{e.r32(sp + 16)}")
        return 1
    def stack_max(_e): return 7
    def set_stat(_e):
        sp = e.mu.reg_read(UC_X86_REG_ESP); asks.append(f"={e.r32(sp + 12)}"); return 0
    def rec_of(_e): return recs[by_npc[e.mu.reg_read(UC_X86_REG_EDX)]]
    def names_of(_e):
        sp = e.mu.reg_read(UC_X86_REG_ESP)
        e.w32(e.r32(sp + 4), 0); e.w32(e.r32(sp + 8), NAMES - 1)
        return NAMES
    hooks = ((0x535f10, rec_of, 1), (0x625480, lambda _e: clvl[0], 3), (0x576330, make, 5), (0x6295b0, stack_max, 1),
             (0x627260, set_stat, 4), (0x575ff0, names_of, 3), (0x536cb0, lambda _e: scratch, 1))
    saved = {a: bytes(e.mu.mem_read(a, 5)) for a, _, _ in hooks}
    slots_before = len(e.slots)
    for a, fn, n in hooks: e.hook(a, fn, n)
    try:
        for level, diff in JOBS:
            for second in (0, 6, 7, 8):
                e.w32(proxy + 8, s); e.w32(proxy + 12, 666)
                e.mu.mem_write(g + 0x6d, bytes([diff])); clvl[0] = level
                for vendor, c in VENDOR_CLASS.items():
                    cand, count, perm, perms = store.lists(e, vendor)
                    rec = recs[c]
                    e.mu.mem_write(rec, bytes(0x80))
                    e.w32(rec, c); e.mu.mem_write(rec + 0x22, bytes([2])); e.mu.mem_write(rec + 0x23, bytes([1]))
                    e.w32(rec + 0x2c, cand); e.w32(rec + 0x30, count); e.w32(rec + 0x34, perm); e.w32(rec + 0x38, perms)
                asks.clear()
                ash, other = npcs[ASHEARA], npcs.get(VENDOR_CLASS.get(second))
                ash_rec, oth_rec = recs[ASHEARA], recs.get(VENDOR_CLASS.get(second))
                second_asks = []
                if mode == "game":
                    e.call(0x578b30, ash, 0, ecx=g, edx=player); asks.clear()
                    if second: e.call(0x578b30, other, 0, ecx=g, edx=player); second_asks = list(asks)
                else:
                    e.call(0x576980, ash, ash_rec + 0x20, ecx=g, edx=player); asks.clear()
                    if mode == "d2d" and second:
                        e.call(0x576980, other, oth_rec + 0x20, ecx=g, edx=player); second_asks = list(asks)
                    e.call(0x576070, ash_rec, ecx=g, edx=ASHEARA)
                table = e.r32(ash_rec + 0x10)
                lst = " ".join(f"{e.r32(table + 16 * k) & 0xffff}:{e.r32(table + 16 * k + 4):08x}:{e.r32(table + 16 * k + 12)}" for k in range(NAMES)) if table else "none"
                out.append(f"{s:08x} {level} {diff} {second}: {' '.join(second_asks)} || {lst} | {e.r32(proxy + 8):08x}")
    finally:
        for a, code in saved.items():
            e.mu.mem_write(a, code)
            e.mu.ctl_remove_cache(a, a + 5)
        for key in list(e.slots)[slots_before:]: del e.slots[key]      # the stub area is small: give the slots back
    return "\n".join(out)


if __name__ == "__main__":
    first, last = (int(v, 0) for v in sys.argv[1].split("-"))
    mode = sys.argv[2] if len(sys.argv) > 2 else "game"
    e = drlg.boot()
    print("\n".join(run(e, i, mode) for i in range(first, last + 1)))
