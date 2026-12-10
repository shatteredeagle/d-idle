#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: the Summoner's three carried skills (Glacial Spike 55, Frost Nova 44, Fire Ball 47) as game.exe makes them, from the ENTRY the think uses.

Copy next to mm_launch.py in a checkout of upstream tools/emu (d60_run.sh does) and run there:
    d60_sum_game.py OUT

For each difficulty a fresh game; the real Summoner (FUN_00555230, class 250); then exactly what FUN_005f85c0 does at its end:
FUN_005dead0(game, unit, Sk?mode byte, skill id, target x / y), which files the mode change (FUN_005a7e60, FUN_006439b0, FUN_00620210, FUN_00649070,
FUN_005a7c20 -> mode overlay FUN_005a4f50 -> events); then the game's own per-frame event runner FUN_005414d0 frame by frame (game +0xa8 + 1),
which reaches the skill's action event and FUN_0059fa30 by itself. Nothing is written: no stat, no level. Each missile made is read back
(FUN_00625480 stats 0x15 / 0x16 and 0x30..0x3b, its level = param +0x30). Line: diff skill frame missile_id level owner_min owner_max pmin pmax stat=value...
Also prints the unit skill level (FUN_006447b0) before the start."""
import sys

from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX, UC_X86_REG_ESP, UC_X86_REG_EAX
from mm_launch import G, ELEM

SKILLS = ((55, "glacial_spike"), (44, "frost_nova"), (47, "fire_ball"))
SC = 7


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(out):
    f = open(out, "w")
    for diff in (0, 1, 2):
        for sid, name in SKILLS:
            g = G(diff)
            e = g.e
            u, x, y = g.unit(250, 0)
            lvl_unit = e.call(0x6447b0, ecx=u, edx=sid)
            made = []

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
            cur = [0]
            hk = e.mu.hook_add(UC_HOOK_CODE, on_call, begin=0x59fa30, end=0x59fa30)
            fr0 = e.r32(g.g + 0xa8)
            r = e.call(0x5dead0, SC, sid, 0, x + 5, y + 5, ecx=g.g, edx=u)
            f.write(f"# diff {diff} skill {name} id {sid} unit_level_before {lvl_unit} start_ret {r} mode {e.r32(u + 0x10)} "
                    f"events {[e.call(0x5415a0, t, ecx=g.g, edx=u) - fr0 for t in range(3)]}\n")
            for fr in range(1, 40):
                cur[0] = fr
                e.w32(g.g + 0xa8, fr0 + fr)
                e.call(0x5414d0, ecx=g.g)
                for rec in made:                  # read right after the frame that made it (a missile unit is freed later)
                    if rec["unit"] and "st" not in rec:
                        m_ = rec["unit"]
                        rec["st"] = {s: s32(e.call(0x625480, m_, s, 0)) for s in ELEM}
                        rec["pm"] = (e.call(0x625480, m_, 0x15, 0), e.call(0x625480, m_, 0x16, 0))
            e.mu.hook_del(hk)
            omin, omax = e.call(0x625480, u, 0x15, 0), e.call(0x625480, u, 0x16, 0)
            for rec in made:
                st = rec["st"]
                pmin, pmax = rec["pm"]
                prm = rec["param"]
                f.write("\t".join(str(v) for v in (diff, name, rec["frame"], prm[4], prm[12], omin, omax, pmin, pmax,
                                                   " ".join(f"{s:#x}={v}" for s, v in st.items() if v))) + "\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


if __name__ == "__main__":
    run(sys.argv[1])
