#!/usr/bin/env python3
"""monfid2b: fresh game.exe think cases for the Act 2 dungeon AIs, ALL cases kept (upstream's mon_ais.py --dump keeps 6 per key).
UNRUN DRAFT (written in the day, no emulator job was allowed; first run is the night run in the trace doc, section 13).

    PYTHONPATH=FORK/tools/emu:EMU python3 mf2b_gen.py [AI,AI,...|all] [cases] [seed] OUTDIR

Runs the head's `mon_ais.py` harness (check / install) for the AIs of the Act 2 dungeon families and writes OUTDIR/mon_ais_cases.inc and
OUTDIR/mon_ais_names.inc in the format tests/monsters/test_monster_ai.cpp includes. SkeletonMage rides in `mon_ais.py`'s own table (0x5f96c0). Skeleton and
SkeletonBow were run at the head in the Act 1 night run (mf1_replay.sh)."""
import os
import random
import sys

import mon_ais as M

AIS = ["Mummy", "GreaterMummy", "Baboon", "SandRaider", "ClawViper", "Scarab", "Swarm", "PantherWoman", "PantherJavelin", "PinHead",
       "SandMaggot", "MaggotEgg", "MaggotLarva", "BatDemon", "SkeletonMage"]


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
        f.write("// tools/emu/mf2b_gen.py: game.exe's own Act 2 dungeon thinks, every case.\n")
        for rows in dumped.values():
            for lines in rows.values():
                f.write("".join(f'"{line}",\n' for line in lines))
    M.write_names(os.path.join(out, "mon_ais_names.inc"))


if __name__ == "__main__":
    sys.exit(main())
