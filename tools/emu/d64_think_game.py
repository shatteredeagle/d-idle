#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp64: Duriel's own think FUN_005f67b0 (MonAI row 'Duriel'), game.exe's code through upstream's mon_ais.py rig, on scenes that carry
Duriel's REAL MonStats numbers: aip1..3 of each difficulty (5/5/6, 33, 50; aip4..8 empty = 0), Skill1..4 = Charge, Jab, Smite, Holy Freeze (the real
Skills.txt ids), velocity 10 / run 15, aidel 15. Every scene has a target (the search found one); `melee` is set per run; the aura is on or off per run;
life, hit flag, the unit seed, the frame and the three control words are random as in mon_ais.py. Tallies the act the think comes to.
Copy next to mon_ais.py (upstream tools/emu) and run there (d64_run.sh):   d64_think_game.py TABLES_DIR OUT [N]"""
import csv
import os
import random
import sys

import emu
import mon_ais


def rows(d, name):
    r = list(csv.reader(open(os.path.join(d, name), encoding="latin-1"), delimiter="\t"))
    return [dict(zip(r[0], x)) for x in r[1:] if x and x[0] and x[0] != "Expansion"]


def run(tables, out, n):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: int(s["Id"]) for s in rows(tables, "skills.txt")}
    d = mons["duriel"]
    ids = [sk[d[f"Skill{k}"]] for k in (1, 2, 3, 4)] + [-1]
    e = emu.Emu()
    mon_ais.install(e)
    f = open(out, "w")
    f.write(f"# Duriel skills {[d[f'Skill{k}'] for k in (1, 2, 3, 4)]} ids {ids[:4]}; aip Normal {[d.get(f'aip{k}') for k in range(1, 9)]} N {d['aip1(N)']} H {d['aip1(H)']}\n")
    for diff in (0, 1, 2):
        for melee in (True, False):
            for aura in (True, False):
                rng = random.Random(20261210 + diff)
                mark, tally = e.brk, {}
                for _ in range(n):
                    e.brk = mark
                    s = mon_ais.setup(rng, "Duriel")
                    suff = ("", "(N)", "(H)")[diff]
                    a = [int(d.get(f"aip1{suff}") or 0), int(d["aip2"] or 0), int(d["aip3"] or 0)] + [int(d.get(f"aip{k}") or 0) for k in range(4, 9)]
                    s.update(diff=diff, aip=a, skills=list(ids), melee=melee, aura=aura, target=True, velocity=int(d["Velocity"]), run=int(d["Run"]), aidel=15)
                    o, ctrl, seed = mon_ais.run_game(e, s, mon_ais.AIS["Duriel"], random.Random(rng.getrandbits(32)))
                    act, pace, effects, asks = mon_ais.outcome(s, o)
                    key = act[0] + (f":slot{act[1]}" if act[0] in ("skill", "seq") else "")
                    if any(x[0] == "aura" for x in effects): key += "+aura"
                    tally[key] = tally.get(key, 0) + 1
                f.write(f"diff {diff} melee {int(melee)} aura_on {int(aura)} n {n} " + " ".join(f"{k}={v}" for k, v in sorted(tally.items())) + "\n")
                f.flush()
    f.close()


if __name__ == "__main__":
    run(sys.argv[1], sys.argv[2], int(sys.argv[3]) if len(sys.argv) > 3 else 3000)
