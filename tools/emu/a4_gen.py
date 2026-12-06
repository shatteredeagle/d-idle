"""act4fid: game.exe's own think run natively for the Act 4 Normal AIs, ALL cases dumped (upstream's mon_ais.py keeps 6 a key).

    PYTHONPATH=<fork head tools/emu>:<emulator> D2_MPQ_DIR=<dir> python a4_gen.py <ai,ai|all> <cases> <seed> --dump <dir>/mon_ais_cases.inc

Reuses mon_ais_act1.py's setup (the second target fed as the primary, as d2d does) and its ORDER, so the case numbers match the head test's
names file. Writes <dir>/mon_ais_cases.inc and <dir>/mon_ais_names.inc. Never runs a game."""
import os
import random
import sys

import mon_ais as M
import mon_ais_act1 as A

ACT4 = ["VileMother", "FingerMage", "Regurgitator", "DoomKnight", "AbyssKnight", "OblivionKnight", "Megademon", "SandLeaper",
        "WillOWisp", "BatDemon", "SandMaggot", "PinHead", "Izual", "Diablo", "Smith", "Minion", "VileDog", "MaggotEgg", "MaggotLarva", "TrappedSoul", "HellMeteor"]


def setup(rng, ai):
    s = A.setup(rng, ai)
    if ai == "WillOWisp" and os.environ.get("A4_WISP_REACHABLE"):
        # the think writes only state 5 (word 3 = its place + 1, 1..5) or 6..12 (word 3 1..4): covmonai2 mai3_ais.py setup3, same restriction
        st = s["ctrl"][0]
        if st >= 5:
            s["ctrl"][0] = min(st, 12)
            s["ctrl"][2] = rng.randint(1, 5) if s["ctrl"][0] == 5 else rng.randint(1, 4)
    return s


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--") and not a.endswith(".inc")]
    which = args[0] if args else "all"
    cases = int(args[1]) if len(args) > 1 else 2000
    rng = random.Random(int(args[2]) if len(args) > 2 else 1)
    for name, addr in A.NEW.items():
        M.AIS.setdefault(name, addr)
    M.ORDER[:] = list(M.AIS)
    M._setup, M.setup = M.setup, setup
    e = M.emu.Emu()
    A.patch(e)
    M.install(e)
    dumped = {}
    for ai in (ACT4 if which == "all" else which.split(",")):
        if ai in M.AIS:
            M.check(e, ai, cases, rng, dumped)
        else:
            print("not in the AI table:", ai)
    path = sys.argv[sys.argv.index("--dump") + 1]
    with open(path, "w") as f:
        f.write("// tools/emu/a4_gen.py --dump: game.exe's own Act 4 monster thinks, a line each.\n")
        for rows in dumped.values():
            for lines in rows.values():
                f.write("".join(f'"{line}",\n' for line in lines))
    M.write_names(os.path.join(os.path.dirname(path), "mon_ais_names.inc"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
