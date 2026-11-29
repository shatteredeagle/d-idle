#!/usr/bin/env python3
"""Per-skill attribution of a Proving Ground run set of loadout.paladin-example-fresh (card demo-paladin-scen).

Usage: python3 -I docs/probes/paladinproof/attrib.py OUTDIR [SCENARIO_ID]
SCENARIO_ID defaults to loadout.paladin-example-fresh; loadout.paladin-example-clone (card paladinlate) uses the same lines.
Reads OUTDIR/<id>_Paladin_<seed>.json (the runner's result: status, assertions, writes after start) and the matching
.bot.log (the bot's own lines), and prints one table: per skill and seed the count of its line, then the skill verdict
(GREEN when its line is there and writes after start is 0 in at least 2 of the runs). Counts come from the whole log,
not from the runner's kept lines. Only the bot's own lines are read: `combat kill ... last_skill=X` (the skill cast
most recently before a kill, not a hit credit), `combat aura up skill=X`, `combat buff skill=X`, `combat move skill=X`.
"""
import glob
import json
import os
import re
import sys

SKILLS = [  # (skill, delivery tuple from capabilities.json, the line that attributes it)
    ("Attack", "damage unit tap contact (generic)", "kill"),
    ("Zeal", "damage unit repeat contact", "kill"),
    ("Blessed Hammer", "damage point repeat", "kill"),
    ("Might", "upkeep self aura", "aura"),
    ("Prayer", "upkeep self aura", "aura"),
    ("Holy Fire", "upkeep self aura", "aura"),
    ("Concentration", "upkeep self aura", "aura"),
    ("Thorns", "upkeep self aura", "aura"),
    ("Holy Shield", "upkeep self state", "buff"),
    ("Charge", "move unit tap contact (driver none)", "move"),
]
MSG = {"kill": ("combat kill", "last_skill"), "aura": ("combat aura up", "skill"), "buff": ("combat buff", "skill"), "move": ("combat move", "skill")}


def scan(log):
    counts, clvl, deaths, first = {}, 0, 0, {}
    with open(log, errors="replace") as f:
        for line in f:
            if not line.startswith("{"):
                continue
            try:
                j = json.loads(line)
            except ValueError:
                continue
            m = j.get("msg")
            if m == "minute":
                clvl = max(clvl, int(j.get("clvl") or 0))
            elif m and m.startswith("character died"):
                deaths += 1
            for kind, (msg, key) in MSG.items():
                if m == msg and j.get(key):
                    k = (kind, j[key])
                    counts[k] = counts.get(k, 0) + 1
                    first.setdefault(k, clvl)
    return counts, clvl, deaths, first


def main(out, sid="loadout.paladin-example-fresh"):
    runs = []
    for res in sorted(glob.glob(os.path.join(out, sid + "_Paladin_*.json"))):
        r = json.load(open(res))
        st = r.get("state") or {}
        w = st.get("writes_after_start", -1)
        log = res[:-5] + ".bot.log"
        counts, clvl, deaths, first = scan(log) if os.path.exists(log) else ({}, 0, 0, {})
        runs.append({"seed": r.get("seed"), "status": r.get("status"), "writes": w, "clvl": clvl, "deaths": deaths,
                     "vmin": r.get("virtual_min"), "wall": r.get("wall_sec"), "counts": counts, "first": first})
    if not runs:
        sys.exit("no results in " + out)
    print("| seed | row status | writes after start | clvl reached | deaths | virtual min | wall s |")
    print("|---|---|---|---|---|---|---|")
    for r in runs:
        print(f"| {r['seed']} | {r['status']} | {r['writes']} | {r['clvl']} | {r['deaths']} | {r['vmin']} | {r['wall']} |")
    print()
    print("| skill | delivery | " + " | ".join(f"seed {r['seed']}" for r in runs) + " | verdict (2 of 3, writes 0) |")
    print("|---|---|" + "---|" * len(runs) + "---|")
    for name, tup, kind in SKILLS:
        cells, green = [], 0
        for r in runs:
            n = r["counts"].get((kind, name), 0)
            fl = r["first"].get((kind, name))
            cells.append(f"{n}" + (f" (from clvl {fl})" if n else ""))
            if n > 0 and r["writes"] == 0:
                green += 1
        verdict = "GREEN" if green >= 2 else "RED"
        print(f"| {name} | {tup} | " + " | ".join(cells) + f" | {verdict} ({green} of {len(runs)}) |")


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else ".", *sys.argv[2:3])
