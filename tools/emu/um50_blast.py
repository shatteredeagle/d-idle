# SPDX-License-Identifier: GPL-3.0-or-later
"""Fire Enchanted's death blast (MonUMod 9, event-2 hook FUN_005a2620) run in game.exe's own code.

    cd <fork>/tools/emu && D2_MPQ_DIR=<mpq dir with bin/game.exe> uv run python <this file> [--dump]

decomp50 (docs/research/decomp50-act1-unique-mods-trace.md). Reuses umod_stats.Game (drlg.boot: all tables
loaded by game.exe itself). The hook FUN_005a2620 is called for a synthetic monster unit; hooked: the stat
getter (FUN_00625480: a dict), the path coordinates (FUN_006488c0 / FUN_00648900), the missile maker
(FUN_0056ecb0, returns a nonzero fake) and the blast applier FUN_0057e090, whose damage record (+8 physical,
+0x10 fire, 256ths) and radius are read back. Real: FUN_006538a0 (MonLvl row), FUN_00611d30 (DifficultyLevels
row), FUN_00483360 (MulDiv), FUN_0045c3e0 (rand on the unit's seed at +0x20).

Prints, per case: row name, difficulty, stat 12 (level), stat 7 (life the unit holds, 256ths), then the record
points and the radius. The claim tested: the damage does not read stat 7 (the unit's own life), only the
MonLvl HP row of its level times MonStats MaxHP, then DifficultyLevels +0x3c, then the per-difficulty factor.
"""
import csv
import io
import os
import sys

sys.path.insert(0, os.getcwd())
import umod_stats                                      # noqa: E402

BLAST = 0x5A2620


def names(e):
    rows = [r for r in csv.DictReader(io.StringIO(e.mpq_file("data\\global\\excel\\monstats.txt").decode("latin-1")), delimiter="\t")
            if r["Id"] and r["Id"] != "Expansion"]
    return [r["Id"] for r in rows]


def hp_max(e, g, row, diff, level):
    """MonLvl HP row of `level` times MonStats MaxHP of the difficulty, as FUN_006538a0 (flags 1) writes it: [out + 4]."""
    out = e.alloc(0x40)
    e.call(0x6538A0, row, 1, diff, level, 1, out)
    return e.s32(out + 4)


def d2d_blast(max_life, diff):
    """components/rules/monsters/uniques.cpp fire_blast + fight/deaths.cpp (pts = roll * 64 / 256), copied."""
    ce = (50, 35, 20)[diff]
    value = max_life * ce // 100
    value = value - value // 4 if diff == 0 else value - value // 3 if diff == 1 else value // 8
    return value * 60 // 100 * 64 / 256, value * 64 / 256


def main():
    g = umod_stats.Game()
    e, u = g.e, g.unit
    ids = names(e)
    seen = []

    def apply(e):
        rec = e.arg(3)
        seen.append((e.s32(rec + 8), e.s32(rec + 0x10), e.arg(2)))
        return 1
    e.hook(0x57E090, apply, 8)
    e.hook(0x56ECB0, lambda e: e.alloc(0x100), 8)       # missile maker: a fake unit
    e.hook(0x6488C0, lambda e: 5000, 1)
    e.hook(0x648900, lambda e: 5000, 1)
    want = sys.argv[1:] or ["fallenshaman1", "skeleton1", "cr_archer1", "fallen2", "brute2", "griswold", "bighead2", "quillrat4", "skmage_pois3", "zombie1", "corruptrogue3"]
    print("#row\tname\tdiff\tlevel\tlife_pts\tlow_phys\thigh_phys\tlow_fire\thigh_fire\tradius\thpmax_lvl3\thpmax_base\td2d_low\td2d_high")
    for name in want:
        if name not in ids:
            continue
        row = ids.index(name)
        for diff in range(3):
            for life_mult in (1, 4):
                results = []
                for seed in range(1, 129):
                    e.mu.mem_write(g.unit, b"\0" * 0x100); e.mu.mem_write(g.data, b"\0" * 0x40)
                    e.mu.mem_write(g.game + 0x6d, bytes([diff]))
                    e.w32(u, 1); e.w32(u + 4, row); e.w32(u + 0x14, g.data); e.w32(u + 0x80, g.game)
                    e.w32(u + 0x2c, e.alloc(0x40)); e.w32(u + 0x20, 0x1234567 + seed); e.w32(u + 0x24, 666)
                    e.mu.mem_write(g.data + 0x16, (0x9).to_bytes(2, "little"))
                    g.stats.clear()
                    lvl = g.level(row, diff) + 3
                    g.stats[(u, 0xc)] = lvl
                    g.stats[(u, 7)] = (1000 * life_mult) << 8
                    seen.clear()
                    e.call(BLAST, 0, 0, ecx=g.game, edx=u)
                    results.append(seen[0] if seen else None)
                got = [r for r in results if r]
                if not got:
                    print(f"{row}\t{name}\t{diff}\t{lvl}\t{1000 * life_mult}\tNO BLAST"); continue
                base = g.level(row, diff)
                hp3, hp0 = hp_max(e, g, row, diff, lvl), hp_max(e, g, row, diff, base)
                d_lo, d_hi = d2d_blast(hp0 * 4, diff)        # a unique's life: x4 in Normal (rows 7 + d), at the base level (pr-mods)
                print(f"{row}\t{name}\t{diff}\t{lvl}\t{1000 * life_mult}\t{min(r[0] for r in got)/256:.2f}\t{max(r[0] for r in got)/256:.2f}\t"
                      f"{min(r[1] for r in got)/256:.2f}\t{max(r[1] for r in got)/256:.2f}\t{got[0][2]}\t{hp3}\t{hp0}\t{d_lo:.2f}\t{d_hi:.2f}")


if __name__ == "__main__":
    main()
