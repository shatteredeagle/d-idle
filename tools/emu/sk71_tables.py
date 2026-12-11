#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp71: how many shipped plan tables (internal/plandata/build-*.json) break the per-skill cap game.exe enforces: a point may be spent only while
clvl >= reqlevel + points already held (FUN_00644750 + FUN_006447d0 / FUN_00644920, sk71_cap.py).  Replays the rows in clvl order (stable) and, for
each skill entry of p points at row level L with n held before, reports a violation when L < reqlevel + n + p - 1 (the last of the p points is refused).
Prints one line per (build, skill) first break and a per-build / per-class count.   usage: sk71_tables.py [REPO_ROOT]"""
import collections
import glob
import json
import os
import sys

root = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(__file__), "..", "..")
caps = json.load(open(os.path.join(root, "data/capabilities/capabilities.json")))["skills"]
total = collections.Counter()
builds = []
for path in sorted(glob.glob(os.path.join(root, "internal/plandata/build-*.json"))):
    name = os.path.basename(path)[6:-5]
    if name == "catalog":
        continue
    d = json.load(open(path))
    held, seen, hits = collections.Counter(), set(), []
    for row in sorted(d.get("rows", []), key=lambda r: r["clvl"]):
        for s in row.get("skills", []):
            k, p = s["skill"], s["points"]
            held[k] += p
            req = caps.get(k, {}).get("reqLevel")
            if req is None or p <= 0 or k in seen:
                continue
            if row["clvl"] < req + held[k] - 1:
                seen.add(k)
                hits.append((row["clvl"], k, held[k], req, row["clvl"] - req + 1))
    builds.append((name, d.get("class", "?"), hits))
    for h in hits:
        print(f"{name} clvl {h[0]}: {h[1]} holds {h[2]}, cap {h[4]} (reqlevel {h[3]})")
bad = [b for b in builds if b[2]]
print(f"\nbuilds {len(builds)}, violating {len(bad)}, (build, skill) breaks {sum(len(b[2]) for b in builds)}")
by = collections.defaultdict(lambda: [0, 0])
for n, c, h in builds:
    by[c][0] += 1
    by[c][1] += bool(h)
for c, (a, b) in sorted(by.items()):
    print(f"  {c}: {b} of {a} builds")
