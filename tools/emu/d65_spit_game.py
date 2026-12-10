#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp65: the Sand Maggot / Devourer / Maggot Queen spit (MissA2 goospit1/3) from the REAL entry FUN_005dead0(game, unit, mode A2 = 5, skill 0, x, y),
then the game's event runner FUN_005414d0 per frame. Missiles made via FUN_0059fa30 are read back (missile id, level, stats 0x15/0x16, 0x30..0x42).
Same harness shape as d60_sum_game.py.   d65_spit_game.py OUT"""
import sys
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EDX, UC_X86_REG_ESP, UC_X86_REG_EAX
from mm_launch import G

ROWS = {68: "sandmaggot1", 70: "sandmaggot3", 284: "maggotqueen1"}
KEEP = [0x15, 0x16, 0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x3b, 0x3c, 0x3d, 0x42]


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(out, mode):
    f = open(out, "w")
    for cls, nm in ROWS.items():
        for diff in (0, 1, 2):
            g = G(diff)
            e = g.e
            u, x, y = g.unit(cls, 0)
            made = []
            cur = [0]

            def on_call(mu, addr, size, _):
                sp = mu.reg_read(UC_X86_REG_ESP)
                p = mu.reg_read(UC_X86_REG_EDX)
                rec = {"frame": cur[0], "param": [e.r32(p + 4 * k) for k in range(14)], "unit": None}
                made.append(rec)
                ret = e.r32(sp)

                def on_ret(mu2, a2, s2, _):
                    rec["unit"] = mu2.reg_read(UC_X86_REG_EAX)
                    mu2.hook_del(h)
                h = mu.hook_add(UC_HOOK_CODE, on_ret, begin=ret, end=ret)
            hk = e.mu.hook_add(UC_HOOK_CODE, on_call, begin=0x59fa30, end=0x59fa30)
            fr0 = e.r32(g.g + 0xa8)
            r = e.call(0x5dead0, mode, 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
            f.write(f"# {nm} diff {diff} entry mode {mode} ret {r} unit mode {e.r32(u + 0x10)} own {e.call(0x625480, u, 0x15, 0)}/{e.call(0x625480, u, 0x16, 0)}\n")
            for fr in range(1, 60):
                cur[0] = fr
                e.w32(g.g + 0xa8, fr0 + fr)
                e.call(0x5414d0, ecx=g.g)
                for rec in made:
                    if rec["unit"] and "st" not in rec:
                        m_ = rec["unit"]
                        rec["st"] = {s: s32(e.call(0x625480, m_, s, 0)) for s in KEEP}
            e.mu.hook_del(hk)
            for rec in made:
                prm = rec["param"]
                st = " ".join(f"{s:#x}={v}" for s, v in rec.get("st", {}).items() if v)
                f.write(f"{nm}\tdiff {diff}\tframe {rec['frame']}\tmissile {prm[4]}\tlevel {prm[12]}\t{st}\n")
            f.write(f"{nm}\tdiff {diff}\tfinal mode {e.r32(u + 0x10)} missiles {len(made)}\n")
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 5)
