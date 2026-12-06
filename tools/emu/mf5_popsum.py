#!/usr/bin/env python3
"""act5fid: summarise ms_pop's spawn0.tsv (game.exe's real Act 5 Normal population, 12 seeds) per MonStats class.
    python3 -I mf5_popsum.py monstats.txt spawn0.tsv > docs/research/data/act5-population.tsv
Columns: class id, AI, units (12 seeds), plain units (flag byte 0), per-clear mean, levels that place it (Levels.txt ids)."""
import collections
import csv
import sys

rows = [d for d in csv.DictReader(open(sys.argv[1], encoding="latin1"), delimiter="\t") if d["Id"] and d["Id"] != "Expansion"]
units, plain, lids = collections.Counter(), collections.Counter(), collections.defaultdict(set)
for line in open(sys.argv[2]):
    if not line.startswith("U"):
        continue
    p = line.split()
    cls = rows[int(p[4])]["Id"]
    units[cls] += 1
    plain[cls] += p[5] == "0"
    lids[cls].add(int(p[1]))
print("class\tai\tunits12\tplain12\tmean_per_clear\tlevels")
for cls, n in units.most_common():
    ai = next(d["AI"] for d in rows if d["Id"] == cls)
    print("\t".join([cls, ai, str(n), str(plain[cls]), "%.1f" % (n / 12), ",".join(map(str, sorted(lids[cls])))]))
