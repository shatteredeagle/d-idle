#!/usr/bin/env python3
"""Combine the Act 1 chart and the four Act 2 part charts into
docs/research/data/fidelity-chart-act1-2.json (card act2matrix).

The part files keep their own layer names and weight fields; this script maps them to the Act 1
schema (11 canonical layers plus three optional extra layers that part B carries), adds `act`,
`part` and a `weight_basis` per family, and keeps weights normalised PER GROUP (Act 1 kill
share is measured from logs; the Act 2 weights are spawn-model weights, tag I, and are never
summed with it). Run from the repo root: python3 -I tools/research/build_fidelity_chart.py
"""
import json
import os

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")
DATA = os.path.join(ROOT, "docs", "research", "data")

CANON = ["stats", "think", "wake", "melee_roll", "cadence", "missiles_flight", "status_effects",
         "regeneration", "velocity", "special", "uniques_champions"]
EXTRA = ["melee_element", "cadence_loop", "missile_record"]

RENAME = {
    "A": {"melee": "melee_roll", "missiles": "missiles_flight", "status": "status_effects",
          "regen": "regeneration", "uniques": "uniques_champions"},
    "B": {"cadence_rate_recovery": "cadence", "missile_flight": "missiles_flight",
          "special_mechanics": "special"},
    "C": {"think_ai": "think", "special_mechanics": "special"},
    "D": {},
}

GROUPS = [
    {"id": "act1", "act": 1, "part": None, "basis": "kill share of 95,912 logged kills (31 lab logs, Paladin and Sorceress sweeps)",
     "weight_tag": "V run", "note": "measured from logs; over-represents Wilderness and Den"},
    {"id": "act2-desert", "act": 2, "part": "desert", "basis": "spawn-model share of the desert levels 41 to 46 (spawnShare)",
     "weight_tag": "I", "note": "model, not a population run; killShare of the logs is kept per family as kill_share_pct"},
    {"id": "act2-dungeons", "act": 2, "part": "dungeons", "basis": "spawn-model share of the dungeon levels 47 to 64",
     "weight_tag": "I", "note": "model (Rarity x group size x area level weight)"},
    {"id": "act2-late", "act": 2, "part": "late", "basis": "expected unit mix of the late Act 2 levels (Rarity x group size, areaxp units)",
     "weight_tag": "I", "note": "model, not a population run"},
    {"id": "act4-levels", "act": 4, "part": "levels", "basis": "share of units in game.exe's own room fill of the five Act 4 Normal levels (6 seeds, ms_spawn.py)",
     "weight_tag": "V run", "note": "a population share, not a kill share; Izual, Hephasto and the Malachai NPC (0.3 percent) are not in a family of this group"},
    {"id": "act4-bosses", "act": 4, "part": "bosses", "basis": "none (Izual, Diablo, Hephasto, the seal bosses and the field superuniques are single kills; weights null)",
     "weight_tag": "U", "note": "boss rows are single kills; no share"},
    {"id": "act2-bosses", "act": 2, "part": "bosses", "basis": "none (no Act 2 kill logs; weights null)",
     "weight_tag": "U", "note": "boss rows are single kills; no share"},
]


# Part B's chart names the ids only inside the family text; these come from its section 2 table (D).
B_IDS = {
    "F1": ["skeleton4", "skeleton5"], "F2": ["sk_archer4", "sk_archer5"],
    "F3": ["skmage_pois3", "skmage_pois4", "skmage_cold4", "skmage_fire3", "skmage_fire4", "skmage_ltng3", "skmage_ltng4"],
    "F4": ["sandraider1", "sandraider3"], "F5": ["baboon1"], "F6": ["pantherwoman1"], "F7": ["slinger2"],
    "F8": ["sandmaggot1", "sandmaggot2", "maggotegg1", "maggotegg2", "maggotbaby1", "maggotbaby2", "maggotqueen1"],
    "F9": ["swarm2"], "F10": ["scarab1", "scarab2", "scarab3"], "F11": ["mummy1", "mummy2", "mummy3"],
    "F12": ["unraveler1", "unraveler2", "radament"], "F13": ["clawviper2", "clawviper3"], "F14": ["batdemon1"],
    "F15": ["blunderbore1"],
    "F16": ["radament", "bloodwitch", "fangskin", "coldworm", "fireeye", "leatherarm"],
}


def load(name):
    with open(os.path.join(DATA, name)) as fh:
        return json.load(fh)


def cell(c, rename):
    out = {"value": c.get("value", c.get("v")), "tag": c["tag"],
           "count": c.get("count", c.get("n")), "note": c["note"]}
    if c.get("partial"):
        out["partial"] = True
    return out


def fam(f, act, part, pcode, group, weight, weight_tag, rename, extra=None):
    cells = f.get("cells") or f["layers"]
    layers = {}
    for k, c in cells.items():
        layers[rename.get(k, k)] = cell(c, rename)
    out = {
        "id": "%s-%s" % (pcode, f["id"]), "source_id": f["id"], "act": act, "part": part,
        "name": f.get("name") or f.get("family"),
        "monster_ids": f.get("monster_ids") or f.get("ids") or [],
        "weight_group": group, "weight": weight, "weight_tag": weight_tag,
        "verdict": f["verdict"], "layers": layers,
    }
    if isinstance(out["monster_ids"], str):
        out["monster_ids"] = [s.strip() for s in out["monster_ids"].replace(",", " ").split() if s.strip()]
    if extra:
        out.update(extra)
    if not out["monster_ids"]:
        out["monster_ids"] = []
    return out


def pct(x):
    return None if x is None else round(x / 100.0, 4)


def main():
    a1 = load("act1-fidelity-chart.json")
    fams = []
    for f in a1["families"]:
        fams.append(fam(f, 1, None, "A1", "act1", f.get("weight"), "V run", {},
                        {"kill_share_pct": f.get("kill_share_pct")}))
    a = load("act2-a-fidelity-chart.json")
    for f in a["families"]:
        w = pct(f.get("spawnShare"))
        fams.append(fam(f, 2, "desert", "A2A", "act2-desert", w, "I", RENAME["A"],
                        {"kill_share_pct": f.get("killShare"), "ai": f.get("ai")}))
    b = load("act2-b-fidelity-chart.json")
    for f in b["families"]:
        fams.append(fam(f, 2, "dungeons", "A2B", "act2-dungeons", pct(f.get("weight_pct")), "I", RENAME["B"],
                        {"ai": f.get("ai"), "levels": f.get("levels"), "monster_ids": B_IDS[f["id"]]}))
    c = load("act2-c-fidelity-chart.json")
    for f in c["families"]:
        fams.append(fam(f, 2, "late", "A2C", "act2-late", pct(f.get("kill_share_weight_pct")), "I", RENAME["C"]))
    d = load("act2-d-fidelity-chart.json")
    for f in d["families"]:
        fams.append(fam(f, 2, "bosses", "A2D", "act2-bosses", None, "U", RENAME["D"]))

    a4 = load("act4-fidelity-chart.json")
    for f in a4["families"]:
        fams.append(fam(f, 4, f["part"], "A4", f["weight_group"], f.get("weight"), f.get("weight_tag", "V run"), {},
                        {"units_sampled": f.get("units_sampled")}))

    tally = {}
    for f in fams:
        key = "act%d%s" % (f["act"], "" if f["part"] is None else "-" + f["part"])
        t = tally.setdefault(key, {"MATCH": 0, "DEVIATES": 0, "UNTESTED": 0})
        t[f["verdict"]] += 1
    total = {"MATCH": 0, "DEVIATES": 0, "UNTESTED": 0}
    for t in tally.values():
        for k, v in t.items():
            total[k] += v

    out = {
        "title": "Act 1, Act 2 and Act 4 monster fidelity chart data (combined)",
        "date": "2026-12-05", "card": "act2matrix",
        "generated_by": "tools/research/build_fidelity_chart.py from the five source files below; edit those, then rerun",
        "sources": ["act1-fidelity-chart.json", "act2-a-fidelity-chart.json", "act2-b-fidelity-chart.json",
                    "act2-c-fidelity-chart.json", "act2-d-fidelity-chart.json", "act4-fidelity-chart.json"],
        "target": "classic 1.14d against the d2d fork head c8e3eeeab (Act 1 night run 2026-12-04; Act 2 parts are static, no run)",
        "acts": [
            {"act": 1, "doc": "docs/research/act1-monster-fidelity-2026-12-04.md", "parts": [],
             "kill_mix": a1["kill_mix"], "weight_basis": "kill share from logs (V run), normalised within Act 1"},
            {"act": 2, "doc": "docs/research/act2-monster-fidelity-{a-desert,b-dungeons,c-late,d-bosses}-2026-12-05.md",
             "parts": ["desert", "dungeons", "late", "bosses"],
             "weight_basis": "spawn-model weights (tag I), normalised within each part; never summed with Act 1 kill share",
             "shared_layers": a.get("sharedLayers"), "part_c_global_layers": c.get("global_layers"),
             "part_d_modifiers": d.get("modifiers")},
            {"act": 4, "doc": "docs/research/act4-monster-fidelity-2026-12-06.md", "parts": ["levels", "bosses"],
             "kill_mix": a4["kill_mix"], "weight_basis": "room-fill population share (V run) for the levels part, normalised within it; bosses null"},
        ],
        "weight_basis": "Weights are normalised per weight_group only. Act 1 is a kill share measured in lab logs (V run); "
                        "each Act 2 part is a spawn-model share (I). Do not add or compare them across groups.",
        "weight_groups": GROUPS,
        "value_legend": a1["value_legend"],
        "tag_legend": dict(a1["tag_legend"], D="data tables equal or read (same MPQ rows)"),
        "layers": CANON, "extra_layers": EXTRA,
        "verdict_tally": {"by_group": tally, "total": total, "families": len(fams)},
        "families": fams,
    }
    path = os.path.join(DATA, "fidelity-chart-act1-2.json")
    with open(path, "w") as fh:
        json.dump(out, fh, separators=(",", ":"))   # compact: the indented file is over the 256 KB game-data guard (docs/process/gamecode-guard.md)
        fh.write("\n")
    print("wrote", path, len(fams), total)


if __name__ == "__main__":
    main()
