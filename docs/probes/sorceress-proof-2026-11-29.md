# Sorceress example proof, 2026-11-29 (card P3, demo-sorc-scen TASK-1231, demo-sorc-promote TASK-1232)

> status: current (agent sorcproof, branch agent/sorcproof). Source: card P3 "Sorceress tuples" of [docs/design/combat-loadout-2026-11-28.md](../design/combat-loadout-2026-11-28.md) (the delivery types the Paladin cannot prove) and the Paladin method of [paladin-proof-2026-11-29.md](paladin-proof-2026-11-29.md). Tags: V = read in a run's result JSON, bot log or run ledger on the worker host (`d2d-lab/sorcproof/`), or in the repo data named; S = read in another doc; U = unverified.

## 1. The example under proof (V, read from the data and the bot's start line)

A fresh Sorceress gets the plan table `sorceress_normal30` (`internal/leveler/build.go` `freshBuild`), whose `combat` key selects the profile `sorceress/cold` of `internal/combat/classdata/profiles.json`. V: the bot's own `class-aware start` line of every run reads `combatProfile=sorceress/cold ... levelerBuild=sorceress_normal30`. Note: `LookupProfile` answers `sorceress/blizzard` for an empty build id, but that is not what a fresh hero plays; the example is the cold profile. Delivery tuples from `data/capabilities/capabilities.json`.

| skill | role in the example | delivery (purpose, target, press; driver) | learned by the plan at clvl |
|---|---|---|---|
| Attack | the basic swing until a bound attack skill exists | generic row | always |
| Charged Bolt | attack, low band (first) | damage, unit, tap; attack (projectile) | 3 |
| Ice Bolt | attack, both bands | damage, unit, tap; attack (projectile) | 12 |
| Ice Blast | attack, band from Ice Blast known (first) | damage, unit, tap; attack (projectile) | 13 |
| Glacial Spike | attack, high band | damage, unit, tap; attack (projectile) | 24 |
| Frost Nova | crowd nova (`novaTick`, bound in the layout) | damage, self, tap; attack (nova) | 6 |
| Frozen Armor | buff group 1 | upkeep, self, tap, observe state; buff | 5 |
| Energy Shield | buff group 2 | upkeep, self, tap, observe state; buff | never |
| Teleport | move row (travel, escape) | move; move | 18 |
| Static Field | layout only (no band, no rule casts it) | damage, self, tap; attack | never |

Not in the example: Lightning and Chain Lightning (the profile's `avoid` list; also broken on the d2d build in use, not attempted), Blizzard (the ground tuple: only in the `blizzard`, `lightning` and `fire` builds, not in the cold profile), Fire Bolt. The plan also buys Warmth (passive) and Telekinesis (driver none).

## 2. The rows and how a skill is attributed

- Two rows in `tools/provingground/scenarios/loadout.json` (written by `python3 -I docs/probes/sorcproof/mkscen.py`, which keeps the Paladin row): `loadout.sorceress-example-fresh` (1800 virtual minutes, wall bound 330) and `loadout.sorceress-example-early` (the same hero, knobs, profile and assertions, cut to 600 virtual minutes and a 44 minute wall bound so that it ends inside a lab window). Both: fresh clvl 1 Sorceress made by the lab d2d, `pre.hero_profile: banked` and nothing else, so no setup verb (V `d2scenario setup ... -class Sorceress -seed 11` prints `verbs: null`, tag `EARNED`); the trigger knobs are the Paladin row's (`quests.board` (1), `resource.pointsDecisions` (1)); seeds 11, 12, 13; tier T4 (window-only).
- Harness: the Paladin row's (P0): a per-run cheat ledger `<out>/<id>_Sorceress_<seed>.cheats.jsonl` with the `runstart` marker; `writes after start` = refused gated writes plus entries after the marker.
- Attribution (`python3 -I docs/probes/sorcproof/attrib.py <out> <scenario id>`): the bot's own info lines over the whole log. Damage skills: `combat kill ... last_skill=X` (the skill cast most recently before a kill, not a hit credit, S `docs/logfields.md`); buffs: `combat buff skill=X`; Teleport: `nav teleport pad` or `combat move ... skill=Teleport`. GREEN = the line is present and writes after start is 0 in at least 2 of 3 runs.
- Teleport attribution gap (V `internal/nav/teleport.go` `hopAt`): a hop that moved logs `nav teleport` at debug, which the Proving Ground log does not keep (V: no debug line in any run log); the info lines are a pad choice, `did not move` and `declined`. The combat escape hop (`combat move use=escape skill=Teleport`) runs only with `combat.deliveryUpkeep` above 0 (dark). So a travel hop that worked leaves no info line; the attribution script reports the three nav counts as context, never as a verdict.
- Smoke (V, 06:05 EST, mechanics only, never counted): one seed, 90 virtual minutes, 275 wall s: clvl 7, `writes after start: 0`, Charged Bolt 562 kill lines from clvl 3, Frozen Armor 24 buff lines from clvl 5, Frost Nova 9 kill lines from clvl 6, Attack 200 (before clvl 3: `combat no bound attack skill, swinging the basic attack`). The smoke row still named the blizzard profile, which is how the cold profile was found.
