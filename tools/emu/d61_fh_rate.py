#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: is the Fire Hit chain's hit rate the rate of FUN_0057d9b0 at the A1 attack rating or at the S1 one?

    d61_run.sh d61_fh_rate.py TABLES_DIR OUT MONSTER_ID DIFF N DEFENCE

Same target as d61_fh_hit.py (a real unit one cell away, defence DEFENCE, may-attack gate -> 1). Three counts over N tries each, all native:
  chain  : FUN_005dead0(game, unit, 14, Fire Hit, target) from the think's entry; the first queued record's hit bit (word 1 of the FUN_0057ca80 argument)
  roll_A1: FUN_0057d9b0(ecx = unit, edx = target; bonus = the skill's to-hit at the unit's level, 0) called directly, the unit in its normal state (the A1 overlay: stat 0x13 as spawned)
  roll_S1: the same after FUN_005a4f50(unit, 8) (stat 0x13 = the S1 value) and FUN_005a4f50(unit, 4) afterwards
The bonus is the number the chain passes (FUN_006449f0: Skills.txt ToHit + LevToHit x (level - 1), read from the real call: 0x14 = 20 at level 1)."""
import sys
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ESP
from mm_launch import G, rows


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(tables, out, mid, diff, n, defence):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    m = mons[mid]; sid = int(sk[m["Skill1"]]["Id"])
    g = G(diff); e = g.e
    e.hook(0x554200, lambda e: 1, 1)
    recs = []
    e.mu.hook_add(UC_HOOK_CODE, lambda mu, a, s, _: recs.append(e.r32(e.r32(mu.reg_read(UC_X86_REG_ESP) + 4) + 4)), begin=0x57ca80, end=0x57ca80)
    u, x, y = g.unit(int(m["hcIdx"]), 0)
    r_, x_, y_ = g.spot(0)
    t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons["zombie1"]["hcIdx"]))
    e.call(0x627260, t, 0x1f, defence, 0)
    for stat in (7, 6): e.call(0x627260, t, stat, 0x7ffff00, 0)
    lvl = s32(e.call(0x6447b0, ecx=u, edx=sid))
    bonus = s32(e.call(0x6449f0, u, sid, lvl, 0))
    st = lambda k: s32(e.call(0x625480, u, k, 0))
    ar_a1 = st(0x13)
    chain = 0
    for k in range(n):
        e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 30); fr0 = e.r32(g.g + 0xa8)
        recs.clear()
        e.call(0x5dead0, 14, sid, t, 0, 0, ecx=g.g, edx=u)
        chain += recs[0] & 1
        for fr in range(1, 25):
            e.w32(g.g + 0xa8, fr0 + fr); e.call(0x5414d0, ecx=g.g)
    a1 = sum(e.call(0x57d9b0, bonus, 0, ecx=u, edx=t) & 1 for _ in range(n))
    e.call(0x5a4f50, ecx=u, edx=8); ar_s1 = st(0x13)
    s1 = sum(e.call(0x57d9b0, bonus, 0, ecx=u, edx=t) & 1 for _ in range(n))
    e.call(0x5a4f50, ecx=u, edx=4)
    line = (f"{mid} diff {diff} unit_level {st(0xc)} skill_level {lvl} skill_tohit_bonus {bonus} target_level {s32(e.call(0x625480, t, 0xc, 0))} target_defence {defence} "
            f"AR_A1 {ar_a1} AR_S1 {ar_s1} N {n} chain {chain / n:.4f} roll_A1 {a1 / n:.4f} roll_S1 {s1 / n:.4f}")
    print(line)
    open(out, "a").write(line + "\n")


if __name__ == "__main__":
    a = sys.argv[1:]
    run(a[0], a[1], a[2], int(a[3]), int(a[4]), int(a[5]))
