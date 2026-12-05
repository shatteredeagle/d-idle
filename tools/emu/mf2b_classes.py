#!/usr/bin/env python3
"""monfid2b: the Act 2 dungeon monster class list (Levels.txt ids 47..64: Sewers 1-3, Harem, Palace Cellar 1-3, Stony Tomb 1-2,
Halls of the Dead 1-3, Claw Viper Temple 1-2, Maggot Lair 1-3), derived from the patched 1.14d tables. Read only: no game, no emulator.

    bash tools/emu/am_env.sh table levels   > levels.txt
    bash tools/emu/am_env.sh table monstats > monstats.txt
    python3 -I tools/emu/mf2b_classes.py levels.txt monstats.txt [--csv]

One line per monster id named in a mon / nmon / umon column of those levels: id, name, AI, level, Velocity/Run, MissA1/A2, skills,
Normal resists (dm/ma/fi/li/co/po), DamageRegen, aidel, rangedtype, the Normal levels that place it."""
import collections
import csv
import sys

LO, HI = 47, 64


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def main(levels_path, monstats_path):
    levels, mons = rd(levels_path), rd(monstats_path)
    ms = {m["Id"]: m for m in mons}
    normal, other = collections.defaultdict(set), collections.defaultdict(set)
    for l in levels:
        if l["Act"] != "1" or not l["Id"].isdigit() or not LO <= int(l["Id"]) <= HI:
            continue
        name = l["LevelName"].strip()
        for i in range(1, 11):
            for pre, bucket in (("mon", normal), ("nmon", other), ("umon", other)):
                v = l.get(f"{pre}{i}", "")
                if v and v != "0":
                    bucket[v].add(name)

    def skill(m, k):
        return m.get(f"Skill{k}", "") + ("@" + m.get(f"Sk{k}lvl", "") if m.get(f"Skill{k}") else "")

    print("id|name|AI|lvl|vel/run|MissA1/A2|skills|resN dm/ma/fi/li/co/po|regen|aidel|ranged|normal levels|note")
    for k in sorted(set(normal) | set(other), key=lambda x: int(ms[x]["hcIdx"])):
        m = ms[k]
        res = "/".join(m[f"Res{t}"] for t in ("Dm", "Ma", "Fi", "Li", "Co", "Po"))
        sk = ",".join(s for s in (skill(m, i) for i in range(1, 5)) if s)
        print("|".join([k, m["NameStr"], m["AI"], m["Level"], m["Velocity"] + "/" + m["Run"], m["MissA1"] + "/" + m["MissA2"], sk,
                        res, m["DamageRegen"], m["aidel"], m["rangedtype"], ",".join(sorted(normal.get(k, []))),
                        "" if k in normal else "NM/H only"]))


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2])
