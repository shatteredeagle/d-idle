# SPDX-License-Identifier: GPL-3.0-or-later
"""HIREPACK: compare hp_order.py's game and d2d outputs per second-vendor case (0 none, 6 Hratli, 7 Alkor, 8 Ormus)."""
import collections
import sys

game, d2d = (open(p).read().split("\n") for p in sys.argv[1:3])
count = collections.Counter()
for a, b in zip(game, d2d):
    if not a:
        continue
    case = a.split(": ")[0].split()[-1]
    (ha, la), (hb, lb) = a.split(" || "), b.split(" || ")
    count[case, "cases"] += 1
    count[case, "line differs"] += a != b
    count[case, "second vendor asks differ"] += ha.split(": ", 1)[1] != hb.split(": ", 1)[1]
    count[case, "Asheara list differs"] += la.split(" | ")[0] != lb.split(" | ")[0]
print(f"lines game {len(game) - 1} d2d-order {len(d2d) - 1}")
for key in sorted(count):
    print(*key, count[key])
