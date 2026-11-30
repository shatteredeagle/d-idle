#!/usr/bin/env python3
"""Writes tools/provingground/scenarios/loadout.json: the Paladin demo build row (card demo-paladin-scen, TASK-1222).

Run from the repo root: python3 -I docs/probes/paladinproof/mkscen.py
The skill list is the default Paladin profile of internal/combat/classdata/profiles.json (the shipped example).
"""
import json


def ll(p, why, mn=1, mx=None):
    a = {"kind": "log_line", "pattern": p, "min": mn, "why": why}
    if mx is not None:
        a["max"] = mx
    return a


def kill(s):
    return ll(r"^combat kill .*\blast_skill=%s\b" % s,
              "skill %s (damage): a kill while it was the last cast, from the bot's own combat kill line (cast log, not a hit credit)" % s)


def aura(s):
    return ll(r"^combat aura up .*\bskill=%s\b" % s,
              "skill %s (upkeep, aura): the aura was confirmed up by the bot's own aura line" % s)


sc = {
    "id": "loadout.paladin-example-fresh",
    "title": "Fresh Paladin plays the shipped example from clvl 1, zero setup writes: every example skill attributed from the bot's own lines",
    "kind": "e2e",
    "tier": "nightly",
    "covers": ["combat.fight"],
    "touches": ["internal/combat/", "internal/leveler/"],
    "matrix": {"classes": ["Paladin"], "seeds": [11, 12, 13]},
    "pre": {"hero_profile": "banked"},
    "trigger": {"goals": "reach:30", "knobs": {"quests.board": 1, "resource.pointsDecisions": 1}},
    "budget": {"virtual_min": 1200, "wall_min": 230},
    "provenance": "No setup write: a fresh level 1 hero made by the lab d2d (--d2d-class), town start, default knobs and the default Paladin profile (the shipped example). Not CHEATED if no_writes holds.",
    "notes": "Card demo-paladin-scen (TASK-1222), design docs/design/combat-loadout-2026-11-28.md amendment (demo build). One run per seed; each skill's assertion is its own verdict: a skill is proven when its assertion and no_writes pass in 2 of 3 seeds (docs/probes/paladin-proof-2026-11-29.md). Skills the default plan table (paladin_normal30_v2) never learns (Holy Shield; Thorns is no longer in the ladders, TASK-1293) or learns late (Holy Fire 16, Blessed Hammer 21, Concentration 23) and Charge (driver none, move lane behind combat.deliveryUpkeep) are expected RED; the row stays RED until a hero reaches them by play. Budget U.",
    "assert": [
        {"kind": "no_writes"},
        ll(r"class-aware start.*levelerBuild=paladin[-_]normal30", "the class default table was selected (the shipped example's plan)"),
        kill("Attack"), aura("Might"), aura("Prayer"), kill("Zeal"), aura("Holy Fire"),
        kill("Blessed Hammer"), aura("Concentration"),
        ll(r"^combat buff .*\bskill=Holy Shield\b", "skill Holy Shield (upkeep, state): the buff cast line"),
        ll(r"^combat move .*\bskill=Charge\b", "skill Charge (move): the gap-closer line"),
        # no death ceiling: a log_line with min 0 and max N > 0 still wants one line (evalLogLine), so "0 to 6 deaths"
        # cannot be written; deaths are counted by attrib.py instead (lab run 2026-11-29: 0, 1, 0)
    ],
}

with open("tools/provingground/scenarios/loadout.json", "w") as f:
    json.dump({"version": "didle.scenario/1", "scenarios": [sc]}, f, indent=1)
    f.write("\n")
