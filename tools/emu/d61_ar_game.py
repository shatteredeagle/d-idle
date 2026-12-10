#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: the attack rating a Fire Hit / Jab swing rolls with, and the numbers of the hit, game.exe's own code.

    d61_run.sh d61_ar_game.py TABLES_DIR OUT

Per difficulty a fresh game; every MonStats row whose Skill1 is Fire Hit or Jab is spawned (FUN_00555230). Before anything the unit's stats are read (the A1 state
a monster has between swings: this is what FUN_005dead0 -> FUN_005cae40 -> FUN_0057ec10 -> FUN_0057d9b0 reads, d61_ar_probe.py: 213 before, 305 only after the hit's overlay):
AR (stat 0x13), dexterity (stat 2), physical min / max (0x15 / 0x16) = the A1 numbers; then the overlays A2 (5) and S1 (8) by FUN_005a4f50 and the same
reads; then A1 again. The skill's level (FUN_006447b0) and its to-hit bonus (FUN_006449f0) for the unit.
Line: diff id level AR_A1 dex min_A1 max_A1 AR_A2 AR_S1 min_S1 max_S1 skill_level bonus skill"""
import sys
from mm_launch import G, rows


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(tables, out):
    mons = rows(tables, "monstats.txt")
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    ids = [m for m in mons if m.get("Skill1") in ("Fire Hit", "Jab")]
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff); e = g.e
        for n, m in enumerate(ids):
            u, x, y = g.unit(int(m["hcIdx"]), n)
            assert u, m["Id"]
            st = lambda k: s32(e.call(0x625480, u, k, 0))
            sid = int(sk[m["Skill1"]]["Id"])
            lvl = s32(e.call(0x6447b0, ecx=u, edx=sid))
            bonus = s32(e.call(0x6449f0, u, sid, lvl, 0))
            a1 = (st(0x13), st(2), st(0x15), st(0x16))
            e.call(0x5a4f50, ecx=u, edx=5); ar2 = st(0x13)
            e.call(0x5a4f50, ecx=u, edx=8); ar_s1, s1min, s1max = st(0x13), st(0x15), st(0x16)
            e.call(0x5a4f50, ecx=u, edx=4)
            assert (st(0x13), st(0x15), st(0x16)) == (a1[0], a1[2], a1[3]), "A1 overlay did not restore " + m["Id"]
            f.write("\t".join(str(v) for v in (diff, m["Id"], st(0xc), a1[0], a1[1], a1[2], a1[3], ar2, ar_s1, s1min, s1max, lvl, bonus, m["Skill1"].replace(" ", "_"))) + "\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], sys.argv[2])
