#!/usr/bin/env python3
"""Per-skill attribution of a Proving Ground run set of loadout.sorceress-example-fresh (card demo-sorc-scen).

Usage: python3 -I docs/probes/sorcproof/attrib.py OUTDIR [SCENARIO_ID]
Same method as docs/probes/paladinproof/attrib.py: reads OUTDIR/<id>_Sorceress_<seed>.json (status, writes after
start) and the matching .bot.log, counts the bot's own info lines over the whole log, and prints one table. A skill
is GREEN when its line is there and writes after start is 0 in at least 2 of the runs. Lines: `combat kill ...
last_skill=X` (the skill cast most recently before a kill, not a hit credit), `combat buff skill=X`, and for Teleport
`combat move skill=Teleport` or the nav hop line `nav teleport` (a hop that moved: the first one in a level logs at info
since card nav-tele-info); context counts `nav teleport pad`, `did not move` and `declined` are never a verdict.
A run the runner did not judge (BLOCKED) never counts toward GREEN.
"""
import glob
import json
import os
import sys

SKILLS = [  # (skill, delivery tuple from capabilities.json, the line kind that attributes it)
    ("Charged Bolt", "damage unit tap (projectile)", "kill"),
    ("Ice Bolt", "damage unit tap (projectile)", "kill"),
    ("Ice Blast", "damage unit tap (projectile)", "kill"),
    ("Glacial Spike", "damage unit tap (projectile)", "kill"),
    ("Frost Nova", "damage self tap (nova)", "kill"),
    ("Static Field", "damage self tap", "kill"),
    ("Frozen Armor", "upkeep self tap, observe state", "buff"),
    ("Energy Shield", "upkeep self tap, observe state", "buff"),
    ("Teleport", "move", "move"),
]


def scan(log):
    counts, clvl, deaths, first, learned, ctx = {}, 0, 0, {}, {}, {"tele_nomove": 0, "tele_declined": 0, "tele_pad": 0}
    with open(log, errors="replace") as f:
        for line in f:
            if not line.startswith("{"):
                continue
            try:
                j = json.loads(line)
            except ValueError:
                continue
            m = j.get("msg") or ""
            k = None
            if m == "minute":
                clvl = max(clvl, int(j.get("clvl") or 0))
            elif m.startswith("character died"):
                deaths += 1
            elif m == "combat kill" and j.get("last_skill"):
                k = ("kill", j["last_skill"])
            elif m == "combat buff" and j.get("skill"):
                k = ("buff", j["skill"])
            elif m == "combat move" and j.get("skill"):
                k = ("move", j["skill"])
            elif m == "nav teleport":
                k = ("move", "Teleport")
            elif m == "nav teleport pad":
                ctx["tele_pad"] += 1
            elif m == "nav teleport did not move":
                ctx["tele_nomove"] += 1
            elif m == "nav teleport declined, walking":
                ctx["tele_declined"] += 1
            if k:
                counts[k] = counts.get(k, 0) + 1
                first.setdefault(k, clvl)
    return counts, clvl, deaths, first, ctx


def main(out, sid):
    runs = []
    for res in sorted(glob.glob(os.path.join(out, sid + "_Sorceress_*.json"))):
        r = json.load(open(res))
        st = r.get("state") or {}
        w = st.get("writes_after_start", -1)
        log = res[:-5] + ".bot.log"
        counts, clvl, deaths, first, ctx = scan(log) if os.path.exists(log) else ({}, 0, 0, {}, {})
        runs.append({"seed": r.get("seed"), "status": r.get("status"), "writes": w, "clvl": clvl, "deaths": deaths,
                     "vmin": r.get("virtual_min"), "wall": r.get("wall_sec"), "counts": counts, "first": first, "ctx": ctx})
    if not runs:
        sys.exit("no results in " + out)
    print("| seed | row status | writes after start | clvl reached | deaths | virtual min | wall s | teleport context (pad, did not move, declined) |")
    print("|---|---|---|---|---|---|---|---|")
    for r in runs:
        c = r["ctx"]
        print(f"| {r['seed']} | {r['status']} | {r['writes']} | {r['clvl']} | {r['deaths']} | {r['vmin']} | {r['wall']} | "
              f"{c.get('tele_pad', 0)}, {c.get('tele_nomove', 0)}, {c.get('tele_declined', 0)} |")
    print()
    print("| skill | delivery | " + " | ".join(f"seed {r['seed']}" for r in runs) + " | verdict (2 of 3, writes 0) |")
    print("|---|---|" + "---|" * len(runs) + "---|")
    for name, tup, kind in SKILLS:
        cells, green = [], 0
        for r in runs:
            n = r["counts"].get((kind, name), 0)
            fl = r["first"].get((kind, name))
            cells.append(f"{n}" + (f" (from clvl {fl})" if n else ""))
            if n > 0 and r["writes"] == 0 and r["status"] != "BLOCKED":
                green += 1
        verdict = "GREEN" if green >= 2 else "RED"
        print(f"| {name} | {tup} | " + " | ".join(cells) + f" | {verdict} ({green} of {len(runs)}) |")
    other = sorted({k for r in runs for k in r["counts"]} - {(kind, n) for n, _, kind in SKILLS})
    if other:
        print()
        print("other attributed lines: " + ", ".join(f"{k[0]} {k[1]}" for k in other))


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else ".", sys.argv[2] if len(sys.argv) > 2 else "loadout.sorceress-example-fresh")
