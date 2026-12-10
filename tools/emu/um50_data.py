# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp50: the data the Act 1 mod handlers read (D) and game.exe's tables around them (V read of memory).

    cd <fork>/tools/emu && D2_MPQ_DIR=.. D2_BUILD=<build dir with mpq-cat> D2_PATCH_INSTALLER=<LODPatch_114d.exe> \
        uv run python <this file>
"""
import csv
import io
import os
import sys

sys.path.insert(0, os.getcwd())
import umod_stats                                      # noqa: E402


def table(e, name):
    text = e.mpq_file("data\\global\\excel\\" + name).decode("latin-1")
    return list(csv.DictReader(io.StringIO(text), delimiter="\t"))


def show(rows, key, names, cols):
    for r in rows:
        if r.get(key, "").lower() in names:
            print("  " + ", ".join(f"{c}={r.get(c, '')}" for c in cols))


def main():
    g = umod_stats.Game()
    e = g.e
    print("# Missiles.txt")
    missiles = table(e, "Missiles.txt")
    cols = ["Missile", "Id", "pCltDoFunc", "pSrvDoFunc", "Range", "LevRange", "Vel", "Param1", "Param2", "SubMissile1", "HitSubMissile1", "ExplosionMissile",
            "Damage", "MinDamage", "MaxDamage", "EMin", "EMax", "ElemType", "EType", "ELen", "HitClass", "SrcDamage", "Size", "Radius", "KnockBack"]
    cols = [c for c in cols if c in missiles[0]]
    print("  columns present:", ",".join(cols))
    show(missiles, "Missile", {"lightunique", "coldunique", "monstercorpseexplode", "buglightning", "corpsepoisoncloud", "nova", "monmagicarrow", "arrow", "firearrow"}, cols)
    for r in missiles:
        if r["Missile"].lower() in ("lightunique", "coldunique"):
            print("  FULL", r["Missile"], {k: v for k, v in r.items() if v and k not in ("*eol",)})
    print("# Skills.txt (amplify damage, MonTeleport)")
    skills = table(e, "Skills.txt")
    for r in skills:
        if r.get("skill", "").lower() in ("amplify damage", "monteleport", "lower resist", "decrepify"):
            print("  " + r["skill"], {k: v for k, v in r.items() if v and k in ("skill", "*Id", "Id", "calc1", "calc2", "calc3", "Param1", "Param2", "Param3", "Param4", "Param5", "Param6", "aurarange", "aurastat1", "aurastatcalc1", "passivestat1", "passivecalc1", "len", "lenpercalc", "Range", "cltmissile", "srvmissile", "Mana", "lvlmana")})
    print("# game.exe memory: aura table 0x73bf68 (5 dwords a row), spectral element table 0x6e21b8")
    for i in range(10):
        print("  aura row", i, [e.s32(0x73BF68 + 20 * i + 4 * k) for k in range(5)])
    print("  spectral 0x6e21b8:", [e.s32(0x6E21B8 + 4 * k) for k in range(20)])
    print("# MonUMod constants")
    umods = e.r32(e.r32(0x744304) + 0xc50)
    for r in (0, 5, 6, 7, 9, 17, 18, 25, 26, 27, 28, 29, 30):
        print("  MonUMod row", r, [e.s32(umods + 0x20 * r + 0x10 + 4 * k) for k in range(5)], "u" , [e.s32(umods + 0x20 * r + 0x1c + 4 * 0)])
    print("# SuperUniques.txt: Act 1 rows")
    for r in table(e, "SuperUniques.txt"):
        if r.get("Superunique", "") in ("Bishibosh", "Rakanishu", "Treehead WoodFist", "Corpsefire", "Coldcrow", "Bonebreak", "Griswold", "Pitspawn Fouldog", "Flamespike the Crawler", "Boneash", "The Countess", "Blood Raven"):
            print("  " + "; ".join(f"{k}={v}" for k, v in r.items() if v and k in ("Superunique", "Name", "Class", "hcIdx", "MonSound", "Mod1", "Mod2", "Mod3", "MinGrp", "MaxGrp", "AutoPos", "Stacks", "Replaceable", "TC", "TC(N)", "TC(NM)", "TC(H)", "Hcidx")))
    print("# DifficultyLevels +0x34/+0x30/+0x3c")
    tab = e.r32(0x744304)
    for d in range(3):
        row = e.call(0x611D30, d)
        print("  diff", d, "champion/unique/ce%:", e.s32(row + 0x34), e.s32(row + 0x30), e.s32(row + 0x3c))


if __name__ == "__main__":
    main()
