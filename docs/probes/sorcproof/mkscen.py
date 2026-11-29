#!/usr/bin/env python3
"""Adds or replaces the Sorceress example row in tools/provingground/scenarios/loadout.json (card demo-sorc-scen).

Run from the repo root: python3 -I docs/probes/sorcproof/mkscen.py [--smoke OUTFILE]
The other rows of loadout.json (the Paladin example) are kept as they are. The skill list is the default Sorceress
profile of internal/combat/classdata/profiles.json (`sorceress/blizzard`, what LookupProfile returns for build "")
with the plan table a fresh Sorceress gets (sorceress_normal30, internal/leveler/build.go freshBuild).
--smoke writes a one-seed copy with a short budget to OUTFILE instead (a mechanics check, never counted).
"""
import json
import sys

PATH = "tools/provingground/scenarios/loadout.json"
ID = "loadout.sorceress-example-fresh"


def ll(p, why, mn=1, mx=None):
    a = {"kind": "log_line", "pattern": p, "min": mn, "why": why}
    if mx is not None:
        a["max"] = mx
    return a


def kill(s, tup):
    return ll(r"^combat kill .*\blast_skill=%s\b" % s,
              "skill %s (damage, %s): a kill while it was the last cast, from the bot's own combat kill line (cast log, not a hit credit)" % (s, tup))


def row():
    return {
        "id": ID,
        "title": "Fresh Sorceress plays the shipped example from clvl 1, zero setup writes: every example skill attributed from the bot's own lines",
        "kind": "e2e",
        "tier": "nightly",
        "covers": ["combat.fight"],
        "touches": ["internal/combat/", "internal/leveler/", "internal/nav/"],
        "matrix": {"classes": ["Sorceress"], "seeds": [11, 12, 13]},
        "pre": {"hero_profile": "banked"},
        "trigger": {"goals": "reach:30", "knobs": {"quests.board": 1, "resource.pointsDecisions": 1}},
        "budget": {"virtual_min": 1800, "wall_min": 330},
        "provenance": "No setup write: a fresh level 1 hero made by the lab d2d (--d2d-class), town start, default knobs and the default Sorceress profile (sorceress/blizzard, the shipped example). Not CHEATED if no_writes holds.",
        "notes": "Card demo-sorc-scen (P3 of docs/design/combat-loadout-2026-11-28.md): the delivery types the Paladin cannot prove. One run per seed; each skill's assertion is its own verdict: a skill is proven when its assertion and no_writes pass in 2 of 3 seeds (docs/probes/sorceress-proof-2026-11-29.md). Budget 1800 virtual minutes (Teleport is learned at clvl 18; the Paladin row reached clvl 14 to 18 in 1200). Expected RED: Ice Blast (learned at 13 but only in the clvl 26 band), Glacial Spike (24), Blizzard (30), Fire Bolt and Static Field (never learned by sorceress_normal30), Teleport (a hop that moved logs at debug only). Lightning and Chain Lightning are not in the example. Budget U.",
        "assert": [
            {"kind": "no_writes"},
            ll(r"class-aware start.*levelerBuild=sorceress[-_]normal30", "the class default table was selected (the shipped example's plan)"),
            ll(r"^combat loadout .*\bprofile=sorceress/blizzard\b", "the default Sorceress profile is the one in use"),
            kill("Charged Bolt", "unit, tap: projectile"),
            ll(r"^combat buff .*\bskill=Frozen Armor\b", "skill Frozen Armor (upkeep, self, state): the bot's own buff line"),
            kill("Frost Nova", "self, tap: nova"),
            kill("Ice Bolt", "unit, tap: projectile"),
            kill("Ice Blast", "unit, tap: projectile"),
            kill("Glacial Spike", "unit, tap: projectile"),
            kill("Blizzard", "point, tap: ground"),
            kill("Fire Bolt", "unit, tap: projectile"),
            ll(r"^(nav teleport pad |combat move .*\bskill=Teleport\b)", "skill Teleport (move): a chosen pad hop or a combat move line (a hop that moved logs at debug only)"),
        ],
    }


def main():
    if len(sys.argv) == 3 and sys.argv[1] == "--smoke":
        sc = row()
        sc["id"] = ID + "-smoke"
        sc["matrix"]["seeds"] = [11]
        sc["budget"] = {"virtual_min": 90, "wall_min": 25}
        sc["notes"] = "mechanics smoke of the row, never counted"
        with open(sys.argv[2], "w") as f:
            json.dump({"version": "didle.scenario/1", "scenarios": [sc]}, f, indent=1)
            f.write("\n")
        return
    with open(PATH) as f:
        doc = json.load(f)
    rows = [s for s in doc["scenarios"] if s["id"] != ID]
    rows.append(row())
    doc["scenarios"] = rows
    with open(PATH, "w") as f:
        json.dump(doc, f, indent=1)
        f.write("\n")


if __name__ == "__main__":
    main()
