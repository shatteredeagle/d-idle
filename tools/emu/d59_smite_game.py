#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp59: a monster's Smite (Skills.txt `Smite`, srvdofunc 150, FUN_005ce9f0 monster branch 0x5cebb6) and the stun length in its damage
record, game.exe's own code. Never runs a game.

Copy next to mm_launch.py (decomp56 / decomp58 rig, upstream tools/emu checkout) and run there (d59_smite_run.sh does):
    d59_smite_game.py game TABLES_DIR OUT

For every MonStats row that carries the skill (Skill1..8) and each difficulty (a booted game each): spawn the monster (FUN_00555230) and a second
unit as its target, take the unit's own skill level (FUN_006447b0), and run FUN_005ce9f0(game, monster; skill, level) natively. Hooked (not the claim):
FUN_00553540 (the target lookup: our target), FUN_00622c40 (reach: 1), FUN_0057ec10 (to-hit: a hit), FUN_0057c1e0 (elements into the target's
life), FUN_0057d4f0 (the after-hit step). Native: FUN_005a4f50 (the A2 stat overlay), FUN_00646ca0 (calc2 = the stun), FUN_0057dbf0 and FUN_0057b7d0
(the record builder, El stun included). A hook on FUN_0057ca80 (apply a record) reads the record game.exe would apply: +0 flags, +4 result flags,
+0x44 stun. Line of OUT: diff row level_arg sk_level mode_overlay_El_stat_0x42 record_stun record_flags record_result."""
import sys

from mm_launch import G, rows, num

def s32(v):
    return v - (1 << 32) if v & 0x80000000 else v


def game(tables, out):
    mons = rows(tables, "monstats.txt")
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    sid = int(sk["Smite"]["Id"])
    holders = [m for m in mons if any(m.get(f"Skill{k}") == "Smite" for k in range(1, 9))]
    target_row = next(m for m in mons if m["Id"] == "zombie1")
    f = open(out, "w")
    f.write(f"# Smite skill id {sid}; monsters carrying it: {[m['Id'] for m in holders]}\n")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        for n, m in enumerate(holders):
            u, x, y = g.unit(int(m["hcIdx"]), 2 * n)
            tgt, tx, ty = g.unit(int(target_row["hcIdx"]), 2 * n + 1)
            assert u and tgt, "spawn failed " + m["Id"]
            cap = []
            e.hook(0x553540, lambda e: tgt, 2)
            e.hook(0x622C40, lambda e: 1, 3)
            e.hook(0x57EC10, lambda e: 1, 3)
            e.hook(0x57C1E0, lambda e: 0, 2)
            e.hook(0x57D4F0, lambda e: 0, 2)
            e.hook(0x57CA80, lambda e: cap.append(bytes(e.mu.mem_read(e.arg(0), 0x70))) or 0, 1)
            ulvl = s32(e.call(0x6447B0, ecx=u, edx=sid))
            for first, lvl in [(True, ulvl)] + [(False, v) for v in range(0, 25)]:
                cap.clear()
                e.call(0x5CE9F0, sid, lvl, ecx=g.g, edx=u)
                if not cap:
                    f.write(f"{diff} {m['Id']} {lvl} {ulvl} NO_RECORD\n"); continue
                rec = cap[-1]
                stun = int.from_bytes(rec[0x44:0x48], "little", signed=True)
                flags = int.from_bytes(rec[0:4], "little")
                res = int.from_bytes(rec[4:6], "little")
                f.write(f"{diff} {m['Id']} {lvl} {ulvl} {stun} {flags:#x} {res:#x} {'UNITLVL' if first else 'SWEEP'}\n")
        print("difficulty", diff, "done")
    f.close()


if __name__ == "__main__":
    if sys.argv[1] == "game":
        game(sys.argv[2], sys.argv[3])
