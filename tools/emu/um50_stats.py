# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp50: per-hit extras of the Act 1 unique mods at spawn (game.exe's own inits via umod_stats.Game.run).

    cd <fork>/tools/emu && D2_MPQ_DIR=.. D2_BUILD=.. D2_PATCH_INSTALLER=.. uv run python <this file> [Normal rows by name]

For each Act 1 Normal class and mod 9 / 17 / 18 / 25 / 27 (single mod, kind u): the unit's level (stat 12 after +3),
the elemental min / max the init wrote (stats 0x30..0x38, in points), the cold length, the mana burn range (stats 0x3e / 0x3f,
256ths, shown in points) and the +damage / +to-hit percent of Extra Strong (mod 5) and the speed of Extra Fast (mod 6).
"""
import os
import sys

sys.path.insert(0, os.getcwd())
import umod_stats                                      # noqa: E402
import um50_blast                                      # noqa: E402  (names())


def main():
    g = umod_stats.Game()
    ids = um50_blast.names(g.e)
    want = sys.argv[1:] or ["fallen1", "fallen2", "fallenshaman1", "brute2", "zombie1", "skeleton1", "goatman1", "quillrat1", "cr1", "vulture1", "bonewarrior1"]
    print("#name\tdiff\tmod\tlevel\tfire\tltng\tcold\tcold_len\tmana\tdmg%\ttohit%\tvel%")
    for name in want:
        if name not in ids:
            continue
        row = ids.index(name)
        for mod in (9, 17, 18, 25, 27, 5, 6):
            out = g.run(row, 0, "u", (mod,))
            lvl, dmg, th, vel = out[0], out[3], out[4], out[5]
            f = f"{out[15]}-{out[16]}"; l = f"{out[17]}-{out[18]}"; c = f"{out[19]}-{out[20]}"
            mana = f"{out[22] / 256:.2f}-{out[23] / 256:.2f}"
            print(f"{name}\t0\t{mod}\t{lvl}\t{f}\t{l}\t{c}\t{out[21]}\t{mana}\t{dmg}\t{th}\t{vel}")


if __name__ == "__main__":
    main()
