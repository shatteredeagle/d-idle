#!/usr/bin/env python3
"""Adds (or replaces) loadout.paladin-example-clone in tools/provingground/scenarios/loadout.json (card paladinlate).

Run from the repo root: python3 -I docs/probes/paladinlate/mkscen.py
Same per-skill assertions as loadout.paladin-example-fresh (docs/probes/paladinproof/mkscen.py), but the hero starts
from the lab corpus set pal-canary-clvl20: a played-clone of the canary Paladin (EARNED, no setup write), so the late
example skills (Blessed Hammer at plan clvl 21, Concentration at 23) are reachable by play. Other rows are kept as is.
"""
import json

PATH = "tools/provingground/scenarios/loadout.json"


def ll(p, why, mn=1):
    return {"kind": "log_line", "pattern": p, "min": mn, "why": why}


def kill(s):
    return ll(r"^combat kill .*\blast_skill=%s\b" % s,
              "skill %s (damage): a kill while it was the last cast, from the bot's own combat kill line (cast log, not a hit credit)" % s)


def aura(s):
    return ll(r"^combat aura up .*\bskill=%s\b" % s,
              "skill %s (upkeep, aura): the aura was confirmed up by the bot's own aura line" % s)


sc = {
    "id": "loadout.paladin-example-clone",
    "title": "Played-clone Paladin (clvl 20, lab corpus) plays the shipped example on, zero writes: the late example skills attributed from the bot's own lines",
    "kind": "e2e",
    "tier": "nightly",
    "covers": ["combat.fight"],
    "touches": ["internal/combat/", "internal/leveler/"],
    "matrix": {"classes": ["Paladin"], "seeds": [11, 12, 13]},
    "pre": {"hero_profile": "banked", "from_save": "pal-canary-clvl20"},
    "trigger": {"goals": "reach:30", "knobs": {"quests.board": 1, "resource.pointsDecisions": 1}},
    "budget": {"virtual_min": 1400, "wall_min": 720},
    "provenance": "No setup write: the hero is a byte-identical copy of a played save (lab corpus set pal-canary-clvl20, provenance played-clone, EARNED), staged by pre.from_save before the d2d starts; town start, default knobs and the default Paladin profile. EARNED while no_writes holds.",
    "notes": "Card paladinlate. The clone is clvl 20: Blessed Hammer (plan clvl 21) and Concentration (23) are learned by play during the run. A skill is proven when its assertion and no_writes pass in 2 of 3 seeds (docs/probes/paladin-late-proof-2026-11-29.md). Holy Shield (never learned by the plan table; Thorns is no longer in the ladders, TASK-1293) and Charge (driver none) are expected RED. Needs PG_HERO_CORPUS on the lab host; without the set the run is BLOCKED. Budget: the clone gains about 60 XP per virtual minute in the Act 1 cellars the level plan picks at clvl 20 (V, 40-minute probe 2026-11-29), on the fixed seeds 11 to 13 the first 70 to 100 minutes gained 130 to 510 XP per minute (V, first launch, stopped because the shared worker host ran at 15 to 35 wall seconds per virtual minute): clvl 21 (94k XP) fits 1400 minutes, clvl 23 (472k) only on the fastest seed. wall_min is wide because a run cut by wall time is not judged.",
    "assert": [
        {"kind": "no_writes"},
        ll(r"class-aware start.*levelerBuild=paladin[-_]normal30", "the class default table was selected (the shipped example's plan)"),
        kill("Attack"), aura("Might"), aura("Prayer"), kill("Zeal"), aura("Holy Fire"),
        kill("Blessed Hammer"), aura("Concentration"),
        ll(r"^combat buff .*\bskill=Holy Shield\b", "skill Holy Shield (upkeep, state): the buff cast line"),
        ll(r"^combat move .*\bskill=Charge\b", "skill Charge (move): the gap-closer line"),
    ],
}

with open(PATH) as f:
    doc = json.load(f)
rows = [s for s in doc["scenarios"] if s["id"] != sc["id"]]
rows.append(sc)
doc["scenarios"] = rows
with open(PATH, "w") as f:
    json.dump(doc, f, indent=1)
    f.write("\n")
