#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp69: summarise d69_units.py output for level 108 (the Chaos Sanctuary): the five seal objects (392..396),
the star (255) and the glow (131) per seed in absolute subtiles; the distinct positions per class; the layout letter
the bot's probes (internal/boss/seals.go: 396 y==5275, 394 x==7773, 392 x==7893) would read; and whether the
other seal of a pair agrees with its partner (a second probe)."""
import collections
import re
import sys

U = re.compile(r"seed (\d+) level 108 unit 2:(\d+) mode (\d+) abs (\d+),(\d+)")
seals = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    m = U.match(line)
    if m:
        s, c, mode, x, y = (int(v) for v in m.groups())
        if c in (392, 393, 394, 395, 396, 255, 131):
            seals[s].setdefault(c, []).append((x, y, mode))
pos = collections.defaultdict(collections.Counter)
combo = collections.Counter()
for s in sorted(seals):
    d = seals[s]
    for c, v in d.items():
        for x, y, m in v:
            pos[c][(x, y)] += 1
    key = []
    for c in (396, 395, 394, 392, 393):
        key.append(str(d.get(c, [("-",)])[0][:2]))
    a_v = d.get(396, [(0, 0)])[0][1] == 5275
    a_s = d.get(394, [(0, 0)])[0][0] == 7773
    a_i = d.get(392, [(0, 0)])[0][0] == 7893
    combo[(a_v, a_s, a_i)] += 1
    print(f"seed {s}: 396 {d.get(396)} 395 {d.get(395)} 394 {d.get(394)} 392 {d.get(392)} 393 {d.get(393)} | bot probe A: viz {a_v} seis {a_s} inf {a_i}")
print("n seeds", len(seals))
for c in sorted(pos):
    print("class", c, dict(pos[c]))
print("layout combos (vizier A, seis A, infector A):", dict(combo))
