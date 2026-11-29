#!/usr/bin/env python3
"""Adds or replaces the Sorceress example row in tools/provingground/scenarios/loadout.json (card demo-sorc-scen).

Run from the repo root: python3 -I docs/probes/sorcproof/mkscen.py [--smoke OUTFILE]
The other rows of loadout.json (the Paladin example) are kept as they are. The skill list is the Sorceress profile a
fresh hero plays: the plan table a fresh Sorceress gets is sorceress_normal30 (internal/leveler/build.go freshBuild),
whose `combat` key picks the profile `sorceress/cold` of internal/combat/classdata/profiles.json (V: the bot's
`class-aware start` line of the smoke run, combatProfile=sorceress/cold). LookupProfile's "" answer (blizzard) is
not what a fresh hero plays.
--smoke writes a one-seed copy with a short budget to OUTFILE instead (a mechanics check, never counted).
"""
import json
import sys

PATH = "tools/provingground/scenarios/loadout.json"
ID = "loadout.sorceress-example-fresh"
ID_EARLY = "loadout.sorceress-example-early"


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
        "budget": {"virtual_min": 1800, "wall_min": 600},
        "provenance": "No setup write: a fresh level 1 hero made by the lab d2d (--d2d-class), town start, default knobs and the default Sorceress profile the plan table selects (sorceress/cold, the shipped example). Not CHEATED if no_writes holds.",
        "notes": "Card demo-sorc-scen (P3 of docs/design/combat-loadout-2026-11-28.md): the delivery types the Paladin cannot prove. One run per seed; each skill's assertion is its own verdict: a skill is proven when its assertion and no_writes pass in 2 of 3 seeds (docs/probes/sorceress-proof-2026-11-29.md). Budget 1800 virtual minutes (Teleport is learned at clvl 18; the Paladin row reached clvl 14 to 18 in 1200). Expected RED: Glacial Spike (plan clvl 24), Energy Shield (never learned by sorceress_normal30), Teleport before clvl 18. Lightning and Chain Lightning are in the profile's avoid list; Blizzard (the ground tuple) is not in the cold profile. Budget U.",
        "assert": [
            {"kind": "no_writes"},
            ll(r"class-aware start.*combatProfile=sorceress/cold.*levelerBuild=sorceress[-_]normal30", "the class default table and the profile it selects (the shipped example)"),
            kill("Charged Bolt", "unit, tap: projectile"),
            ll(r"^combat buff .*\bskill=Frozen Armor\b", "skill Frozen Armor (upkeep, self, state): the bot's own buff line"),
            kill("Frost Nova", "self, tap: nova"),
            kill("Ice Bolt", "unit, tap: projectile"),
            kill("Ice Blast", "unit, tap: projectile"),
            kill("Glacial Spike", "unit, tap: projectile"),
            ll(r"^combat buff .*\bskill=Energy Shield\b", "skill Energy Shield (upkeep, self, state): the bot's own buff line"),
            ll(r"^(combat move .*\bskill=Teleport\b|nav teleport aimed=)", "skill Teleport (move): the combat move line, or the nav hop line (the first hop that moved in a level logs at info since card nav-tele-info)"),
        ],
    }


def early():
    """The same row, cut to the early skills: 450 virtual minutes (clvl 13 was reached by 360 to 480 in the lab run
    of 2026-11-29). The wall bound is a safety cap only: a bot cut by it is BLOCKED (not judged), V that run."""
    sc = row()
    sc["id"] = ID_EARLY
    sc["title"] = "Fresh Sorceress plays the shipped example from clvl 1 for 450 virtual minutes, zero setup writes: the early example skills attributed from the bot's own lines"
    sc["budget"] = {"virtual_min": 450, "wall_min": 180}
    sc["notes"] = ("Card demo-sorc-scen: the early cut of " + ID + " (same hero, knobs, profile and assertions), sized to "
                   "end in about one wall hour (8 to 11 virtual minutes per wall minute at 3 slots); the skills learned by clvl 13 (Charged Bolt 3, Frozen Armor 5, Frost Nova 6, "
                   "Ice Bolt 12, Ice Blast 13) can be proven by it, the later ones only by the full row. The wall bound "
                   "is a generous cap only (no lab window applies, user grant 2026-11-26): a run cut by it is BLOCKED. Budget U.")
    return sc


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
    rows = [s for s in doc["scenarios"] if s["id"] not in (ID, ID_EARLY)]
    rows.append(row())
    rows.append(early())
    doc["scenarios"] = rows
    with open(PATH, "w") as f:
        json.dump(doc, f, indent=1)
        f.write("\n")


if __name__ == "__main__":
    main()
