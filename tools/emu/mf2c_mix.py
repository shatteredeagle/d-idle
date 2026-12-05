#!/usr/bin/env python3
"""monfid2c: expected unit mix of the late Act 2 Normal levels (INFERRED, not a game.exe population run).

    python3 -I tools/emu/mf2c_mix.py levels.txt monstats.txt internal/levelplan/areaxp.csv

Per level: weight of a list slot = Rarity x mean(MinGrp, MaxGrp) of the row (a duplicated list entry counts twice), share =
weight / sum of weights (I: the room fill of game.exe may weigh differently; the real population is `ms_spawn.py`, not run
for this card). Level weight = units_mean of the level (V run, 12 seeds, areaxp.csv columns: lid,area,units_mean,...).
Prints per-level shares and the family weights over the Part C levels (46, 65, 66-72, 74; 73 has no population row)."""
import collections
import csv
import sys

PARTC = ["46", "65", "66", "67", "68", "69", "70", "71", "72", "74"]


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def main(levels_path, monstats_path, areaxp_path):
    L = {l["Id"]: l for l in rd(levels_path)}
    M = {m["Id"]: m for m in rd(monstats_path) if m["Id"]}
    units = {}
    for line in open(areaxp_path):
        if line.startswith("#") or not line.strip():
            continue
        f = line.strip().split(",")
        if f[0].isdigit():
            units[f[0]] = float(f[2])
    tot = collections.Counter()
    for lid in PARTC:
        lst = [L[lid].get(f"mon{i}", "") for i in range(1, 11)]
        lst = [x for x in lst if x and x != "0"]
        w = collections.Counter()
        for k in lst:
            m = M[k]
            w[k] += int(m["Rarity"] or 1) * (int(m["MinGrp"] or 1) + int(m["MaxGrp"] or 1)) / 2
        s = sum(w.values())
        print(lid, L[lid]["LevelName"], "units_mean", units[lid], " ".join(f"{k}:{100*v/s:.1f}%" for k, v in w.most_common()))
        for k, v in w.items():
            tot[k] += units[lid] * v / s
    t = sum(tot.values())
    print("late Act 2 weight (units x share), %:")
    for k, v in tot.most_common():
        print(f"  {k} {100*v/t:.1f}")


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    main(*sys.argv[1:])
