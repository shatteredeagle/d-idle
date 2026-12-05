#!/usr/bin/env python3
"""monfid2a: Act 2 outdoor desert monster class list, derived from the patched 1.14d tables (docs/process/mpq-data-reading.md).

    bash tools/emu/am_env.sh table levels   > levels.txt
    bash tools/emu/am_env.sh table monstats > monstats.txt
    python3 -I tools/emu/mf2a_classes.py levels.txt monstats.txt [LID,LID,...]

Default level ids 41..46 (Rocky Waste, Dry Hills, Far Oasis, Lost City, Valley of Snakes, Canyon of the Magi; the Name column of
the patched table calls them Desert 1..5 and Valley of the Kings). One line per monster id named in a Normal (mon), Nightmare
(nmon) or Hell (umon) column, with AI, level, Velocity/Run, MissA1/A2, skills, Normal resists, DamageRegen, aidel, rangedtype, the
areas per column, plus the level rows' MonDen / NumMon / MonWndr. Read only: no game, no emulator."""
import collections
import csv
import sys


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def main(lp, mp, lids):
    levels, ms = rd(lp), {m["Id"]: m for m in rd(mp)}
    cols = {"N": collections.defaultdict(set), "NM": collections.defaultdict(set), "H": collections.defaultdict(set)}
    for l in levels:
        if l["Id"] not in lids:
            continue
        print("#level", l["Id"], l["Name"], "MonDen", l["MonDen"], "NumMon", l["NumMon"], "MonWndr", l.get("MonWndr"), "rangedspawn", l.get("rangedspawn"))
        for i in range(1, 11):
            for pre, c in (("mon", "N"), ("nmon", "NM"), ("umon", "H")):
                v = l.get(f"{pre}{i}", "")
                if v and v != "0":
                    cols[c][v].add(l["Id"])

    def skill(m, k):
        return m.get(f"Skill{k}", "") + ("@" + m.get(f"Sk{k}lvl", "") if m.get(f"Skill{k}") else "")

    print("id|name|AI|lvl|vel/run|MissA1/A2|skills|resN dm/ma/fi/li/co/po|regen|aidel|ranged|Normal lids|NM lids|H lids")
    allids = set(cols["N"]) | set(cols["NM"]) | set(cols["H"])
    for k in sorted(allids, key=lambda x: int(ms[x]["hcIdx"])):
        m = ms[k]
        res = "/".join(m[f"Res{t}"] for t in ("Dm", "Ma", "Fi", "Li", "Co", "Po"))
        sk = ",".join(s for s in (skill(m, i) for i in range(1, 5)) if s)
        print("|".join([k, m["NameStr"], m["AI"], m["Level"], m["Velocity"] + "/" + m["Run"], m["MissA1"] + "/" + m["MissA2"], sk, res,
                        m["DamageRegen"], m["aidel"], m["rangedtype"]] + [",".join(sorted(cols[c].get(k, []))) for c in ("N", "NM", "H")]))


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2], (sys.argv[3] if len(sys.argv) > 3 else "41,42,43,44,45,46").split(","))
