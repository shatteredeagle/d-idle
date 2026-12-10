#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61c: the attack rating of every to-hit roll of a Sand Raider's Fire Hit swing, game.exe's own code, with a forced hit pattern.

Copy next to mm_launch.py in a checkout of upstream tools/emu (d61c_run.sh does) and run there:
    d61c_run.sh d61c_flurry.py TABLES_DIR OUT [BLOCK]

Per difficulty a fresh game; per Fire Hit row (sandraider1..10) the real monster (FUN_00555230) and a zombie one cell away (life set large: setup write on a
probe unit). Each swing starts exactly as the think does, FUN_005dead0(game, unit, 14, Skill1, target, 0, 0), then the event runner FUN_005414d0 per frame
(game +0xa8) for 30 frames. Native: the whole chain, the roll FUN_0057ec10 and the S1 overlay FUN_005a4f50.
Hooked (not the claim): FUN_00554200 -> 1 (the side relation test).
Instruments (read only except one): a code hook at 0x57dba2 (inside FUN_0057d9b0, the monster branch of the roll) reads eax = stat 0x13 the roll uses and
[ebp+8] = the to-hit bonus; a code hook at 0x5caed8 (the return of FUN_0057ec10 inside FUN_005cae40) reads the roll's bit 0 and, unless BLOCK, REPLACES
bit 0 by the scripted pattern bit of that roll (the roll itself ran natively, so its rating is read at the real instant; the pattern makes every
hit / miss history reachable). Pattern bit k scripts roll k of the swing; later rolls (never applied) script 0.
With BLOCK (the question "does a blocked roll set the hit bit?"): no pattern; the target's block chance (FUN_00622720, stdcall 2) is hooked to 1000 so FUN_0057dfb0
takes its block branch (the code at 0x57e06e..0x57e082 returns 1), and the roll's bit 0 is read as the game computed it.
Line: diff id level pattern | roll_index frame AR bonus bit_natural bit_used ... | life_loss_frames
"""
import sys
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EBX, UC_X86_REG_EBP, UC_X86_REG_EAX
from mm_launch import G, rows


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(tables, out, block):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    ids = [m["Id"] for m in mons.values() if m.get("Skill1") == "Fire Hit"]
    f = open(out, "w")
    cur = {"unit": 0, "frame": 0, "pattern": 0, "rolls": [], "n": 0, "blocks": 0}
    e = None
    def at_block(mu, a, s, _): cur["blocks"] += 1
    def at_pass(mu, a, s, _):   # 0x57ecd2: FUN_0057d9b0's result (the to-hit roll passed), before the block test
        if cur["rolls"] and len(cur["rolls"][-1]) == 6: cur["rolls"][-1].append(mu.reg_read(UC_X86_REG_EAX) & 1)
    def at_rating(mu, a, s, _):
        if mu.reg_read(UC_X86_REG_EBX) != cur["unit"]: return
        ebp = mu.reg_read(UC_X86_REG_EBP)
        cur["rolls"].append([cur["n"], cur["frame"], s32(mu.reg_read(UC_X86_REG_EAX)), s32(e.r32(ebp + 8)), None, None]); cur["n"] += 1
    def at_ret(mu, a, s, _):
        if not cur["rolls"] or cur["rolls"][-1][4] is not None: return
        r = cur["rolls"][-1]; ax = mu.reg_read(UC_X86_REG_EAX)
        r[4] = ax & 1
        if block: r[5] = ax & 1
        else:
            want = (cur["pattern"] >> r[0]) & 1 if r[0] < 3 else 0
            mu.reg_write(UC_X86_REG_EAX, (ax & ~1) | want); r[5] = want
    for diff in (0, 1, 2):
        g = G(diff); e = g.e
        if diff == 0:   # drlg.boot() hands the same emulator to every G(): hook once
            e.hook(0x554200, lambda e: 1, 1)
            if block: e.hook(0x622720, lambda e: 1000, 2)

        if diff == 0:
            e.mu.hook_add(UC_HOOK_CODE, at_rating, begin=0x57dba2, end=0x57dba2)
            e.mu.hook_add(UC_HOOK_CODE, at_ret, begin=0x5caed8, end=0x5caed8)
            e.mu.hook_add(UC_HOOK_CODE, at_pass, begin=0x57ecd2, end=0x57ecd2)
            e.mu.hook_add(UC_HOOK_CODE, at_block, begin=0x57e080, end=0x57e080)   # FUN_0057dfb0's block branch (mov eax, 1)

        for n, mid in enumerate(ids):
            m = mons[mid]; sid = int(sk[m["Skill1"]]["Id"])
            u, x, y = g.unit(int(m["hcIdx"]), n)
            r_, x_, y_ = g.spot(n)
            t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons["zombie1"]["hcIdx"]))
            assert u and t
            for stat in (7, 6): e.call(0x627260, t, stat, 0x7ffff00, 0)
            flurry = "flurry" in m["Sk1mode"]
            pats = [0] if block else (range(8) if flurry else range(2))
            if block: pats = [0, 0]
            for pat in pats:
                cur.update(unit=u, frame=0, pattern=pat, rolls=[], n=0, blocks=0)
                e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 30)
                fr0 = e.r32(g.g + 0xa8)
                lvl = s32(e.call(0x625480, u, 0xc, 0)); dex = s32(e.call(0x625480, u, 2, 0))
                e.call(0x5dead0, 14, sid, t, 0, 0, ecx=g.g, edx=u)
                losses = []
                for fr in range(1, 31):
                    cur["frame"] = fr
                    b = e.call(0x625480, t, 6, 0)
                    e.w32(g.g + 0xa8, fr0 + fr); e.call(0x5414d0, ecx=g.g)
                    if e.call(0x625480, t, 6, 0) < b: losses.append(fr)
                f.write(f"{diff}\t{mid}\t{lvl}\t{pat}\tdex {dex}\t" + " ".join(f"{r[0]}:{r[1]}:{r[2]}:{r[3]}:{r[4]}:{r[5]}:{r[6] if len(r) > 6 else '-'}" for r in cur["rolls"]) + f"\tblock_branch {cur['blocks']}\tloss " + ",".join(map(str, losses)) + "\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


if __name__ == "__main__":
    a = sys.argv[1:]
    run(a[0], a[1], len(a) > 2 and a[2] == "BLOCK")
