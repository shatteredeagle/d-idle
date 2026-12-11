#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp80: d2d's rules::hands_ok (components/rules/rules.cpp, read at the fork head), ported line for line, against the
pairs table game.exe's FUN_0063dbc0 gave (`ms_run.sh d80_gate.py pairs > pairs.tsv`).

    MPQCAT=.../mpq-cat D2_MPQ_DIR=.../mpq python3 d80_port.py pairs.tsv

Prints the number of cases and how many differ. Tables (ItemTypes, Weapons, Armor, Misc) from the 1.14d MPQ folder."""
import csv
import os
import subprocess
import sys


def table(name):
    out = subprocess.run([os.environ["MPQCAT"], os.environ["D2_MPQ_DIR"], "data\\global\\excel\\" + name], capture_output=True, check=True).stdout
    rows = list(csv.reader(out.decode("latin-1").splitlines(), delimiter="\t"))
    return [dict(zip(rows[0], x)) for x in rows[1:] if len(x) > 20 or name == "ItemTypes.txt"]


T = {x["Code"]: x for x in table("ItemTypes.txt") if x.get("Code")}
ITEMS = {}
for f in ("Weapons.txt", "Armor.txt", "Misc.txt"):
    for x in table(f):
        if x.get("code"):
            ITEMS[x["code"]] = x


def anc(c, s=None):
    s = s if s is not None else set()
    if c in s or c not in T:
        return s
    s.add(c)
    for k in ("Equiv1", "Equiv2"):
        if T[c][k]:
            anc(T[c][k], s)
    return s


typ = lambda c: ITEMS[c]["type"]
isa = lambda c, t: t in anc(typ(c))
two = lambda c: ITEMS[c].get("2handed") == "1"
one_or_two = lambda c: ITEMS[c].get("1or2handed") == "1"


def hands_ok(a, b, cls):
    ta, tb = T[typ(a)], T[typ(b)]
    if ta["Shoots"] and isa(b, ta["Shoots"]):
        return True
    if tb["Shoots"] and isa(a, tb["Shoots"]):
        return True
    if ta["Quiver"] or tb["Quiver"]:
        return False
    blocks = lambda c: two(c) and not (cls == 4 and one_or_two(c))
    if blocks(a) or blocks(b):
        return False
    wa, wb = isa(a, "weap"), isa(b, "weap")
    if wa and wb:
        return cls == 4 or (cls == 6 and isa(a, "h2h") and isa(b, "h2h"))
    return wa != wb


rows = [l.split() for l in open(sys.argv[1]) if not l.startswith("#")]
bad = [r for r in rows if hands_ok(r[1], r[2], int(r[0])) != (r[3] == "1")]
print(len(rows), "cases, port vs game.exe differ:", len(bad), bad[:5])
