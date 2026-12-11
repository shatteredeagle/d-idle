#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp56: the melee side parts El1..3 of EVERY MonStats row, game.exe's own code (extends upstream mm_launch.py, as sv45_el.py).

Copy next to mm_launch.py in a checkout of upstream tools/emu (d56_el_run.sh does) and run there:

    d56_el_game.py game TABLES_DIR OUT   for every row with an El slot: spawn it (FUN_00555230) in a game of each difficulty, for each mode its
                                         El slots name set the mode overlay (FUN_005a4f50), read the unit's level (stat 12) and every stat
                                         0..0xff that the overlay changed (FUN_00625480). Never runs a game.
    d56_el_game.py cmp OUT D2D_OUT       compare the elemental pairs (stats 0x30..0x3b) with `d56_el_d2d` (d2d's rules::monster_stats)

Line of OUT (tab separated): diff row mode level then stat=value pairs of the changed stats. Elements in points (FUN_005a4f50 stores the row value after FUN_006538a0), poison
min / max x 10 a frame and length (stat 0x3b) in frames."""
import os
import sys

from mm_launch import G, MODE, rows, num

MODE = dict(MODE, S2=9, S3=10, S4=11)


def game(tables, out):
    mons = [m for m in rows(tables, "monstats.txt") if any(m.get(f"El{k}Type") for k in (1, 2, 3))]
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        for n, m in enumerate(mons):
            for mode in sorted({m.get(f"El{k}Mode") for k in (1, 2, 3) if m.get(f"El{k}Type")} & set(MODE)):
                u, x, y = g.unit(int(m["hcIdx"]), n)
                if not u:
                    print("spawn failed", m["Id"]); break
                before = [e.call(0x625480, u, s, 0) for s in range(0x100)]
                e.call(0x5a4f50, ecx=u, edx=MODE[mode])
                lvl = e.call(0x625480, u, 12, 0)
                ch = []
                for s in range(0x100):
                    v = e.call(0x625480, u, s, 0)
                    if s != 12 and v != before[s]:
                        ch.append(f"{s:#x}={v - (1 << 32) if v & 0x80000000 else v}")
                f.write("\t".join([str(diff), m["Id"], mode, str(lvl), *ch]) + "\n")
        print("difficulty", diff, "done")
    f.close()


def cmp(game_out, d2d_out):
    """d2d lines: diff id level k type pct min max dur mode. element types: fire 0, ltng 1, cold 2, pois 3, magic 4 (others: reported only)."""
    d2d = {}
    for l in open(d2d_out):
        t = l.split()
        if len(t) >= 10 and t[0].isdigit(): d2d.setdefault((int(t[0]), t[1], int(t[2])), []).append(t)
    bad = tot = h1 = hbad = rand_ = 0
    other = {}
    for l in open(game_out):
        t = l.rstrip("\n").split("\t"); diff, mid, mode, lvl = int(t[0]), t[1], t[2], int(t[3])
        st = {int(k, 16): int(v) for k, v in (p.split("=") for p in t[4:])}
        rec = lambda s: st.get(s, 0)
        want = {0: (rec(0x30), rec(0x31)), 1: (rec(0x32), rec(0x33)), 4: (rec(0x34), rec(0x35)),
                2: (rec(0x36), rec(0x37)), 3: (rec(0x39), rec(0x3a), rec(0x3b)),
                5: (rec(0x3c), rec(0x3d)), 6: (rec(0x3e), rec(0x3f)), 7: (rec(0x40), rec(0x41)), 8: (rec(0x42), 0)}   # life / mana / stamina drain, stun (length)   # FUN_005a4f50 stores points (poison x 10, length x 2; life / mana / stamina drain 0x3c..0x41 and the stun length 0x42 as the table says); the chance (rand(100) < pct) is rolled here, so a row under 100 percent may carry no stat: compared only when it did
        want = {k: v for k, v in want.items() if v[:2] != (0, 0)}
        for s in st:
            if s not in range(0x30, 0x43): other.setdefault((mid, mode), set()).add(s)
        rows_ = d2d.get((diff, mid, lvl))
        tot += 1
        if rows_ is None: print("no d2d line", diff, mid, lvl); bad += 1; continue
        def conv(r, src):
            if r[4] == "8": return (int(src[8]), 0)    # a stun is its length alone
            return (int(src[6]), int(src[7])) if r[4] != "3" else (int(src[6]) * 10, int(src[7]) * 10, 2 * int(src[8]))   # d2d's El convention for poison
        have, hyp = {}, {}
        slot0 = next((r for r in rows_ if r[3] == "0"), None)
        for r in rows_:
            if r[4] in ("0", "1", "2", "3", "4", "5", "6", "7", "8") and r[9].upper() == mode and (int(r[5]) >= 99 or int(r[4]) in want):
                have[int(r[4])] = conv(r, r)
                hyp[int(r[4])] = conv(r, slot0 if slot0 else r)   # hypothesis H1: every slot takes slot 0's min / max / length (what FUN_005a4f50 does)
        have = {k: v for k, v in have.items() if v[:2] != (0, 0)}
        hyp = {k: v for k, v in hyp.items() if v[:2] != (0, 0)}
        if any(r[4] == "-3" and r[9].upper() == mode for r in rows_): rand_ += 1; continue    # type rand: the game picks the element by the unit seed, not compared
        if not want and not any(int(r[5]) >= 99 for r in rows_ if r[9].upper() == mode and r[4] != "-1"): continue   # chance under 100 percent and the roll failed: nothing to compare
        if want == hyp and want != have: h1 += 1
        if any(r[4] == "10" or r[4] == "-2" for r in rows_) : pass
        ok = want == have
        if not ok: bad += 1
        if want != hyp: hbad += 1
        print("OK " if ok else "DIFF", "H1ok" if want == hyp else "H1no", diff, mid, mode, lvl, "game", want, "d2d", have, "h1", hyp)
    for k, v in sorted(other.items()): print("OTHER-STATS", k, sorted(hex(s) for s in v))
    print(f"type rand cases skipped {rand_}"); print(f"cases {tot} differ {bad}; differ under H1 (slot 0 numbers for every slot) {hbad}; cases H1 fixes {h1}")
    return 1 if bad else 0


if __name__ == "__main__":
    a = sys.argv[1:]
    if a and a[0] == "game": game(a[1], a[2])
    elif a and a[0] == "cmp": sys.exit(cmp(a[1], a[2]))
    else: print(__doc__)
