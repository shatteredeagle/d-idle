#!/usr/bin/env python3
"""monfid2b: spawn weight per behaviour family for the Act 2 dungeon levels (Levels.txt ids 47..64), a stand-in for a kill mix.

    python3 -I tools/emu/mf2b_weights.py levels.txt monstats.txt internal/levelplan/areaxp.csv [ASSUMED_UNITS]

Weight of a level = units_mean of its row in areaxp.csv (V run, 12 seeds, game.exe's room population; ids 47-49 and 55-64 exist).
Levels 51-54 (Harem 2, Palace Cellar 1-3) have no row: ASSUMED_UNITS (default 100, I) stands in. A level's weight is split over the
slots of its mon1..mon10 list in equal parts (a repeated id counts twice; NumMon = 3 types are chosen per level, so equal slots
are the expected share, I). Harem 1 (id 50) holds no monsters. Prints family, weight, percent."""
import collections
import csv
import sys

FAMILY = {"skeleton4": "Skeleton", "skeleton5": "Skeleton", "sk_archer4": "SkeletonBow", "sk_archer5": "SkeletonBow",
          "sandraider1": "SandRaider", "sandraider3": "SandRaider", "baboon1": "Baboon", "pantherwoman1": "PantherWoman",
          "slinger2": "PantherJavelin", "sandmaggot1": "SandMaggot", "sandmaggot2": "SandMaggot", "swarm2": "Swarm",
          "scarab1": "Scarab", "scarab2": "Scarab", "scarab3": "Scarab", "mummy1": "Mummy", "mummy2": "Mummy", "mummy3": "Mummy",
          "unraveler1": "GreaterMummy", "unraveler2": "GreaterMummy", "clawviper2": "ClawViper", "clawviper3": "ClawViper",
          "batdemon1": "BatDemon", "blunderbore1": "PinHead"}


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def main(levels, monstats, areaxp, assumed=100.0):
    lv = {int(l["Id"]): l for l in rd(levels) if l["Act"] == "1" and l["Id"].isdigit()}
    units = {}
    for line in open(areaxp):
        p = line.split(",")
        if p[0].isdigit():
            units[int(p[0])] = float(p[2])
    w, total = collections.Counter(), 0.0
    for i in range(47, 65):
        mons = [lv[i][f"mon{k}"] for k in range(1, 11) if lv[i][f"mon{k}"] not in ("", "0")]
        if not mons:
            continue
        u = units.get(i, assumed)
        total += u
        for m in mons:
            w[FAMILY.get(m, "SkeletonMage" if m.startswith("skmage") else m)] += u / len(mons)
    for k, v in w.most_common():
        print(f"{k}|{v:.0f}|{100 * v / total:.1f}")
    print(f"total|{total:.0f}")


if __name__ == "__main__":
    if len(sys.argv) < 4:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2], sys.argv[3], *(float(a) for a in sys.argv[4:5]))
