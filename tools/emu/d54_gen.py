#!/usr/bin/env python3
"""decomp54: fresh game.exe think cases for the Act 2 AIs, EVERY case kept (upstream's mon_ais.py --dump keeps 6 per key).

    PYTHONPATH=FORK/tools/emu:EMU python3 d54_gen.py [AI,AI,...|all] CASES SEED OUTDIR

Uses the head's own mon_ais.py harness (install / check) and writes OUTDIR/mon_ais_cases.inc and mon_ais_names.inc in the format
tests/monsters/test_monster_ai.cpp includes. Same idea as mf2b_gen.py (draft, never run); the AI list here is the AI column of monstats.txt
for the monsters the Act 2 levels place (mon1..mon10, Normal) plus the Act 2 bosses and the other-think rows. Never runs a game."""
import os
import random
import sys

import mon_ais as M

# monstats AI of every id placed in an Act 2 level (levels.txt Act 1, mon1..mon10) and the bosses: see the trace, section 2.
AIS = ["Baboon", "BatDemon", "ClawViper", "GreaterMummy", "Mummy", "PantherJavelin", "PantherWoman", "PinHead", "SandLeaper",
       "SandMaggot", "SandRaider", "Scarab", "Swarm", "Vulture", "Vampire", "SkeletonMage",
       "Duriel", "Summoner", "MaggotEgg", "MaggotLarva", "SandMaggotQueen",
       "BatDemonOther", "SandMaggotOther", "DimVision", "Terror"]


def main():
    which = sys.argv[1] if len(sys.argv) > 1 else "all"
    cases = int(sys.argv[2]) if len(sys.argv) > 2 else 3000
    rng = random.Random(int(sys.argv[3]) if len(sys.argv) > 3 else 1)
    out = sys.argv[4] if len(sys.argv) > 4 else "."
    os.makedirs(out, exist_ok=True)
    e = M.emu.Emu()
    M.install(e)
    dumped = {}
    for ai in (AIS if which == "all" else which.split(",")):
        M.check(e, ai, cases, rng, dumped)
    with open(os.path.join(out, "mon_ais_cases.inc"), "w") as f:
        f.write("// tools/emu/d54_gen.py: game.exe's own Act 2 thinks, every case.\n")
        for rows in dumped.values():
            for lines in rows.values():
                f.write("".join(f'"{line}",\n' for line in lines))
    M.write_names(os.path.join(out, "mon_ais_names.inc"))


if __name__ == "__main__":
    sys.exit(main())
