#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp66: from d66_units.py's output, check the pad rule: in every room, every pad class (192, 304, 305, 306) has exactly two units.
    d66_pairs.py d66_units_out.txt"""
import collections
import re
import sys

PAD = (192, 304, 305, 306)
tot, odd, per_seed = collections.Counter(), 0, collections.defaultdict(collections.Counter)
for line in open(sys.argv[1]):
    m = re.match(r"seed (\d+) room (\d+),(\d+) .*?\| (.*)", line)
    seed, rest = int(m[1]), m[4]
    c = collections.Counter(int(i) for t, i in re.findall(r"(\d+):(\d+) m\d+ \d+,\d+", rest) if t == "2" and int(i) in PAD)
    for k, v in c.items():
        tot[k] += v
        per_seed[seed][k] += v
        if v != 2:
            odd += 1
            print("not two:", line.split("|")[0], k, v)
print("pads by class", dict(sorted(tot.items())), "seeds", len(per_seed), "room-class groups not of two:", odd)
print("per seed counts identical:", len({tuple(sorted(c.items())) for c in per_seed.values()}) == 1)
