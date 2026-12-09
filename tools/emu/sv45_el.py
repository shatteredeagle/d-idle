#!/usr/bin/env python3
"""decomp45: the owner's elemental pair of a Skeleton Mage or Vampire, game.exe's own code (extends upstream mm_launch.py / mm_diff.py).

Copy this file next to mm_launch.py in a checkout of upstream tools/emu (sv45_el_run.sh does) and run there:

    sv45_el.py game TABLES_DIR OUT     spawn each SkeletonMage / Vampire row (FUN_00555230) in a game of each difficulty, set the A1 mode
                                       overlay (FUN_005a4f50), read stat 12 (level), make its MissA1 missile (FUN_0059fa30) and read the
                                       record's stats 0x30..0x3b (FUN_00625480); Skeleton Mage rows only
    sv45_el.py cmp OUT D2D_OUT         compare with `sv45_el_d2d` (d2d's rules::monster_stats elements at the same level)

Line of OUT (tab separated): diff row level then the twelve stats 0x30..0x3b (fire min max, lightning min max, magic min max, cold min max
and length, poison min max length; 256ths except lengths). Never runs a game."""
import os
import sys

from mm_launch import G, MODE, ELEM, rows, num

AIS = ("SkeletonMage", "Vampire")


def game(tables, out):
    mons = [m for m in rows(tables, "monstats.txt") if m.get("AI") == "SkeletonMage"]   # a Vampire's A1 is melee: no missile carries its El1
    mis = {r["Missile"]: r for r in rows(tables, "missiles.txt")}
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        for n, m in enumerate(mons):
            u, x, y = g.unit(int(m["hcIdx"]), n)
            if not u:
                print("spawn failed", m["Id"]); continue
            e.call(0x5a4f50, ecx=u, edx=MODE["A1"])
            lvl = e.call(0x625480, u, 12, 0)
            p = e.alloc(0x60)                                   # the MissA1 shot (FUN_0059fa30 as mm_diff.py), level 1
            for i, v in {0: 0x21, 1: u, 4: int(mis[m["MissA1"]]["Id"]), 5: x, 6: y, 7: x + 8, 8: y + 3, 0xc: 1}.items(): e.w32(p + 4 * i, v)
            mu = e.call(0x59fa30, ecx=g.g, edx=p)
            if not mu:
                print("no missile", m["Id"]); continue
            st = [e.call(0x625480, mu, s, 0) for s in ELEM]     # the elements the record carries (the owner's El1 at this difficulty)
            st = [v - (1 << 32) if v & 0x80000000 else v for v in st]
            f.write("\t".join(str(v) for v in (diff, m["Id"], lvl, *st)) + "\n")
        print("difficulty", diff, "done")
    f.close()


def cmp(game_out, d2d_out):
    """d2d lines: diff id level k type pct min max dur mode (one per element slot); element types: fire 0, ltng 1, cold 2, pois 3, magic 4."""
    d2d = {}   # d2d lines: diff id level k type pct min max dur mode
    for l in open(d2d_out):
        t = l.split()
        if len(t) >= 9 and t[0].isdigit(): d2d.setdefault((int(t[0]), t[1], int(t[2])), []).append(t)
    bad = tot = 0
    for l in open(game_out):
        t = l.rstrip("\n").split("\t"); diff, mid, lvl = int(t[0]), t[1], int(t[2]); st = [int(v) for v in t[3:]]
        want = {0: (st[0] >> 8, st[1] >> 8), 1: (st[2] >> 8, st[3] >> 8), 4: (st[4] >> 8, st[5] >> 8), 2: (st[6] >> 8, st[7] >> 8), 3: (st[9], st[10], st[11])}   # poison: per frame in 256ths and frames (the other pairs in 256ths: points)
        want = {k: v for k, v in want.items() if v[:2] != (0, 0)}
        rows_ = d2d.get((diff, mid, lvl))
        tot += 1
        if rows_ is None: print("no d2d line", diff, mid, lvl); bad += 1; continue
        have = {}
        for r in rows_:
            if r[4] != "-1" and r[9] == "A1" and int(r[5]) >= 99: have[int(r[4])] = (int(r[6]), int(r[7])) if r[4] != "3" else (int(r[6]) * 10, int(r[7]) * 10, 2 * int(r[8]))   # poison: El convention, x 10 a frame for 2 x dur frames
        have = {k: v for k, v in have.items() if v[:2] != (0, 0)}
        ok = want == have
        if not ok: bad += 1
        print("OK " if ok else "DIFF", diff, mid, lvl, "game", want, "d2d", have)
    print(f"cases {tot} differ {bad}")
    return 1 if bad else 0


if __name__ == "__main__":
    a = sys.argv[1:]
    if a and a[0] == "game": game(a[1], a[2])
    elif a and a[0] == "cmp": sys.exit(cmp(a[1], a[2]))
    else: print(__doc__)
