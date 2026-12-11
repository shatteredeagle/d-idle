#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp56: the El1..3 side parts of every MonStats row that has one (D: the patched 1.14d tables), Normal / Nightmare / Hell.

    tools/emu/run-on-worker.sh d56_el.py > docs/research/data/decomp56-el-rows.txt
Table dump only: proves nothing about game.exe (tag D).
"""
from monstats import table

rows = [r for r in table("monstats") if r.get("id") and r["id"] != "Expansion"]
heads = list(rows[0].keys())
for r in rows:
    for k in ("1", "2", "3"):
        t = r.get("el%stype" % k, "")
        if not t: continue
        vals = []
        for d in ("", "(n)", "(h)"):
            vals.append("/".join(r.get(c, "") for c in ("el%smind" % k + d, "el%smaxd" % k + d, "el%sdur" % k + d)))
        print(r["id"], "El" + k, "type=" + t, "mode=" + r.get("el%smode" % k, ""), "pct=" + r.get("el%spct" % k, ""), "N,NM,H min/max/dur:", " ; ".join(vals))
