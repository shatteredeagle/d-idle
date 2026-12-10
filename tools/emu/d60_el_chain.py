#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp60: audit of decomp56's oracle. decomp56 called the mode overlay FUN_005a4f50 on a fresh unit by itself. The real caller is the mode entry
FUN_005a7c20 (reached through FUN_005dead0, the way the think starts a skill), which first runs FUN_005a68e0 (leave the old mode), FUN_005a63f0
(the rate and the mode's start), THEN the overlay. This script runs BOTH ways on the same unit sequence (same game seed, same spawn order, so
the same unit seeds) and prints, per (difficulty, row, mode), the El / damage stats after: `direct` (decomp56's way) and `chain` (the real entry).
    d60_el_chain.py direct|chain TABLES OUT        then   d60_el_chain.py cmp DIRECT_OUT CHAIN_OUT
A line: diff row mode level then stat=value of the stats 0x15 0x16 0x30..0x42 (non-zero only). Nothing is written to the game."""
import sys

from mm_launch import G, MODE, rows, num

MODE = dict(MODE, S2=9, S3=10, S4=11)
KEEP = [0x15, 0x16] + list(range(0x30, 0x43))


def game(kind, tables, out):
    mons = [m for m in rows(tables, "monstats.txt") if any(m.get(f"El{k}Type") for k in (1, 2, 3))]
    f = open(out, "w")
    for diff in (0, 1, 2):
        g = G(diff)
        e = g.e
        for n, m in enumerate(mons):
            for mode in sorted({m.get(f"El{k}Mode") for k in (1, 2, 3) if m.get(f"El{k}Type")} & set(MODE)):
                u, x, y = g.unit(int(m["hcIdx"]), n)
                if not u:
                    continue
                if kind == "direct":
                    e.call(0x5a4f50, ecx=u, edx=MODE[mode])
                else:
                    e.call(0x5dead0, MODE[mode], 0, 0, x + 5, y + 5, ecx=g.g, edx=u)
                lvl = e.call(0x625480, u, 12, 0)
                st = []
                for s in KEEP:
                    v = e.call(0x625480, u, s, 0)
                    if v:
                        st.append(f"{s:#x}={v - (1 << 32) if v & 0x80000000 else v}")
                f.write("\t".join([str(diff), m["Id"], mode, str(lvl), str(e.r32(u + 0x10)), *st]) + "\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


def cmp(a, b):
    A = [l.rstrip("\n").split("\t") for l in open(a)]
    B = [l.rstrip("\n").split("\t") for l in open(b)]
    same = diff = 0
    for x, y in zip(A, B):
        if x[:4] == y[:4] and x[5:] == y[5:]:
            same += 1
        else:
            diff += 1
            print("DIFF", x[:4], "direct", x[5:], "chain", y[4:])
    print(f"cases {len(A)} chain {len(B)} same {same} differ {diff}")


if __name__ == "__main__":
    if sys.argv[1] == "cmp":
        cmp(sys.argv[2], sys.argv[3])
    else:
        game(sys.argv[1], sys.argv[2], sys.argv[3])
