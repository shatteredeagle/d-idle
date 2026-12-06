#!/usr/bin/env python3
"""act4fid: the Act 4 Normal monster class list and the spawn-model weights, derived from the patched 1.14d tables (D).

    bash tools/emu/am_env.sh table levels > levels.txt ; ... table monstats > monstats.txt ; ... table superuniques > superuniques.txt
    python3 -I tools/emu/a4_classes.py levels.txt monstats.txt [superuniques.txt]

Prints one line per monster id named in an Act 4 (Levels.txt Act 3) mon column: AI, level, velocity / run, skills, Normal resists,
aidel, Rarity, group size, the areas, and the spawn-model share: per level an equal weight, inside it Rarity x mean group size of each
named row (tag I, the model of the Act 2 parts; no population run). Then the Act 4 superuniques. Read only: no game, no emulator."""
import collections
import csv
import sys


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def main(levels_path, monstats_path, su_path=None):
    levels, mons = rd(levels_path), rd(monstats_path)
    ms = {m["Id"]: m for m in mons}
    areas = [l for l in levels if l["Act"] == "3" and l["Name"] and l["Id"] != "103"]
    share = collections.defaultdict(float)
    where = collections.defaultdict(list)
    for l in areas:
        rows = [l.get(f"mon{i}", "") for i in range(1, 11)]
        rows = [r for r in rows if r and r != "0"]
        w = {r: float(ms[r]["Rarity"] or 1) * (int(ms[r]["MinGrp"] or 1) + int(ms[r]["MaxGrp"] or 1)) / 2 for r in rows}
        tot = sum(w.values())
        for r in rows:
            share[r] += w[r] / tot / len(areas)
            where[r].append(l["Name"].replace("Act 4 - ", ""))
    print("id|name|AI|lvl|vel/run|skills|resN dm/ma/fi/li/co/po|aidel|rarity|grp|share|areas")
    for k in sorted(share, key=lambda x: int(ms[x]["hcIdx"])):
        m = ms[k]
        sk = ",".join(m[f"Skill{i}"] for i in range(1, 9) if m.get(f"Skill{i}"))
        res = "/".join(m.get(c) or "0" for c in ("ResDm", "ResMa", "ResFi", "ResLi", "ResCo", "ResPo"))
        print(f"{k}|{m['NameStr']}|{m['AI']}|{m['Level']}|{m['Velocity']}/{m['Run']}|{sk}|{res}|{m['aidel']}|{m['Rarity']}|"
              f"{m['MinGrp']}-{m['MaxGrp']}|{share[k]:.4f}|{','.join(where[k])}")
    print("sum", round(sum(share.values()), 4))
    if su_path:
        for s in rd(su_path):
            if s["Class"] in ("megademon3", "willowisp3", "vilemother2", "regurgitator2", "doomknight3", "fingermage3", "hephasto"):
                print("SU", s["Superunique"], s["Class"], "hcIdx", s["hcIdx"], "mods", s["Mod1"], s["Mod2"], s["Mod3"], "group", s["MinGrp"], s["MaxGrp"], "TC", s["TC"])


if __name__ == "__main__":
    main(*sys.argv[1:4])
