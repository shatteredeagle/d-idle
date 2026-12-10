#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp64: Duriel as game.exe's real room population makes him (Duriel's Lair, level 73): monsters.dump's path
(FUN_0052d0f0 per room -> preset unit FUN_00555910 -> FUN_005b2a00 -> FUN_00555230 + FUN_005b1cf0), no stubs beyond the quest stubs
objgroups.quest_stubbed uses. After the population each class-211 unit is read: level, life, defence, resists, damage, velocity, mode, mods.
No writes. Copy next to mm_launch.py (upstream tools/emu checkout) and run there:   d64_lair_game.py OUT [SEEDS]"""
import sys

from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ECX

import drlg
import monsters
import objgroups

ST = {"level": 12, "hp": 6, "maxhp": 7, "def": 31, "phys": 36, "magic": 37, "fire": 39, "ltng": 41, "cold": 43, "pois": 45,
      "tohit": 19, "velpct": 67, "mindmg": 21, "maxdmg": 22, "exp": 13}
LAIR = 73
LOD = True      # game byte +0x6a = 1: a Lord of Destruction game (the L- MonLvl columns, monster-stats-trace Q2 'harness trap')

_new_game = monsters.new_game


def new_game_lod(e, seed, difficulty=0):
    g = _new_game(e, seed, difficulty)
    if LOD: e.mu.mem_write(g + 0x6a, bytes([1]))
    return g


monsters.new_game = new_game_lod


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(out, seeds):
    if len(sys.argv) > 3 and sys.argv[3] == "classic": globals()["LOD"] = False
    f = open(out, "w")
    e = drlg.boot()
    for diff in (0, 1, 2):
        for seed in seeds:
            units = []
            h = e.mu.hook_add(UC_HOOK_CODE, lambda mu, a, s, _: units.append(mu.reg_read(UC_X86_REG_ECX)), begin=0x5b2edf, end=0x5b2edf)
            try:
                line = objgroups.quest_stubbed(e, monsters.dump, seed, LAIR, diff)
            finally:
                e.mu.hook_del(h)
            for u in units:
                cls = e.r32(u + 4)
                if cls != 211: continue
                v = {k: s32(e.call(0x625480, u, s, 0)) for k, s in ST.items()}
                v["hp"] //= 256; v["maxhp"] //= 256
                mode = e.r32(u + 0x10)
                mods = bytes(e.read(e.r32(u + 0x14) + 0x1c, 9)).rstrip(b"\0")
                flags = e.r32(u + 0xc4)
                f.write(f"diff {diff} seed {seed} unit {u:#x} mode {mode} flags {flags:#x} mods {list(mods)} " + " ".join(f"{k}={n}" for k, n in v.items()) + "\n")
            for l in line.splitlines():
                if any(t.startswith("211") for t in l.split(": ", 1)[-1].split()):
                    f.write(f"# popline diff {diff} seed {seed}: {l}\n")
            f.flush()
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], range(1, 1 + int(sys.argv[2])) if len(sys.argv) > 2 else (1,))
