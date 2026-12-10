#!/usr/bin/env python3
"""monfid2c: Act 2 late-level monster class list, derived from the patched 1.14d tables (docs/process/mpq-data-reading.md).

    bash tools/emu/am_env.sh table levels   > levels.txt
    bash tools/emu/am_env.sh table monstats > monstats.txt
    python3 -I tools/emu/mf2c_classes.py levels.txt monstats.txt [LEVEL_ID ...]

Default levels: 46 Canyon of the Magi, 65 Ancient Tunnels, 66-72 Tal Rasha tombs, 73 Duriel's Lair, 74 Arcane Sanctuary.
One line per monster id named in a Normal `mon`1..10 column of those Levels rows (nmon / umon columns are NM / Hell lists):
id, name, AI, level, Velocity/Run, MissA1/A2, skills, Normal resists (dm/ma/fi/li/co/po), DamageRegen, aidel, aip1..aip5,
rangedtype, minion, MinGrp-MaxGrp, Rarity, the levels that place it. Read only: no game, no emulator."""
import collections
import csv
import sys


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    head = rows[0]
    return [dict(zip(head, r)) for r in rows[1:]]


def main(levels_path, monstats_path, ids):
    levels, mons = rd(levels_path), rd(monstats_path)
    ms = {m["Id"]: m for m in mons if m["Id"] and m["Id"] != "Expansion"}
    placed = collections.defaultdict(list)
    lists = {}
    for l in levels:
        if l["Id"] not in ids:
            continue
        lst = [l.get(f"mon{i}", "") for i in range(1, 11)]
        lst = [x for x in lst if x and x != "0"]
        lists[l["Id"]] = (l["LevelName"], lst)
        for k in set(lst):
            placed[k].append(l["Id"])
    print("levels:")
    for i in sorted(lists, key=int):
        print(" ", i, lists[i][0], "NumMon", [l for l in levels if l["Id"] == i][0]["NumMon"], " ".join(lists[i][1]))

    def skill(m, k):
        return m.get(f"Skill{k}", "") + ("@" + m.get(f"Sk{k}lvl", "") if m.get(f"Skill{k}") else "")

    print("id|name|AI|lvl|vel/run|MissA1/A2|skills|resN dm/ma/fi/li/co/po|regen|aidel|aip1-5|ranged|minions|grp|rarity|levels")
    for k in sorted(placed, key=lambda x: int(ms[x]["hcIdx"])):
        m = ms[k]
        res = "/".join(m[f"Res{t}"] for t in ("Dm", "Ma", "Fi", "Li", "Co", "Po"))
        sk = ",".join(s for s in (skill(m, i) for i in range(1, 5)) if s)
        aip = "/".join(m[f"aip{i}"] for i in range(1, 6))
        print("|".join([k, m["NameStr"], m["AI"], m["Level"], m["Velocity"] + "/" + m["Run"], m["MissA1"] + "/" + m["MissA2"], sk,
                        res, m["DamageRegen"], m["aidel"], aip, m["rangedtype"], m["minion1"] + "+" + m["minion2"],
                        m["MinGrp"] + "-" + m["MaxGrp"], m["Rarity"], ",".join(sorted(placed[k], key=int))]))


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    ids = set(sys.argv[3:]) or {"46", "65", "66", "67", "68", "69", "70", "71", "72", "73", "74"}
    main(sys.argv[1], sys.argv[2], ids)
