#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp64: compare Duriel's spawn stats and swing stats, game.exe (d64_lair_game.py, d64_swing_game.py) against d2d (d64_lair_d2d).
    d64_cmp.py lair_game.txt swing_game.txt lair_d2d.txt        prints each field per difficulty and 'N of M equal'; exit 1 on a difference."""
import re
import sys

KEYS = "level hp def phys magic fire ltng cold pois tohit mindmg maxdmg exp".split()


def fields(line):
    return {k: int(v) for k, v in re.findall(r"(\w+)=(-?\d+)", line)}


def main(game, swing, d2d):
    gl = {}
    for line in open(game):
        if line.startswith("diff"):
            diff = int(line.split()[1])
            f = fields(line)
            if diff in gl and any(gl[diff][k] != f[k] for k in KEYS): print(f"game seeds differ at diff {diff}")
            gl.setdefault(diff, f)
    dl, sw_d = {}, {}
    for line in open(d2d):
        if line.startswith("diff"): dl[int(line.split()[1])] = fields(line)
        if line.startswith("swing"):
            p = line.split()
            sw_d[(int(p[1]), p[2])] = fields(line)
    sw_g = {}
    for line in open(swing):
        p = line.split()
        sw_g[(int(p[1]), p[2])] = fields(line)
    bad = total = 0
    for diff in (0, 1, 2):
        row = []
        for k in KEYS:
            total += 1
            same = gl[diff][k] == dl[diff][k]
            bad += not same
            row.append(f"{k}={gl[diff][k]}" + ("" if same else f"!d2d={dl[diff][k]}"))
        print(f"diff {diff} spawn: " + " ".join(row))
    for key in sorted(sw_g):
        g, d = sw_g[key], sw_d[key]
        pairs = [("tohit", g["tohit"], d["tohit"]), ("min", g["min"], d["min"]), ("max", g["max"], d["max"])]
        total += len(pairs)
        for n, a, b in pairs: bad += a != b
        print(f"diff {key[0]} {key[1]}: game tohit/min/max {g['tohit']}/{g['min']}/{g['max']} stun {g.get('stun')}; d2d {d['tohit']}/{d['min']}/{d['max']}" + ("" if all(a == b for _, a, b in pairs) else "  DIFF"))
    print(f"{total - bad} of {total} fields equal")
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:4]))
