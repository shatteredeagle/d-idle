# Sorceress example proof, 2026-11-29 (card P3, demo-sorc-scen TASK-1231, demo-sorc-promote TASK-1232)

> status: current (agents sorcproof and sorcproof2, branches agent/sorcproof and agent/sorcproof2; the judged runs and the promotion are sections 6 and 7, which supersede the verdict of section 4). Source: card P3 "Sorceress tuples" of [docs/design/combat-loadout-2026-11-28.md](../design/combat-loadout-2026-11-28.md) (the delivery types the Paladin cannot prove) and the Paladin method of [paladin-proof-2026-11-29.md](paladin-proof-2026-11-29.md). Tags: V = read in a run's result JSON, bot log or run ledger on the worker host (`d2d-lab/sorcproof/`), or in the repo data named; S = read in another doc; U = unverified.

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
- Attribution (`python3 -I docs/probes/sorcproof/attrib.py <out> <scenario id>`): the bot's own info lines over the whole log. Damage skills: `combat kill ... last_skill=X` (the skill cast most recently before a kill, not a hit credit, S `docs/logfields.md`); buffs: `combat buff skill=X`; Teleport: `combat move ... skill=Teleport` only. GREEN = the line is present and writes after start is 0 in at least 2 of 3 runs.
- Teleport attribution gap, closed by card nav-tele-info (section 6): before it (V `internal/nav/teleport.go` `hopAt`) a hop that moved logs `nav teleport` at debug, which the Proving Ground log does not keep (V: no debug line in any run log); the info lines are a pad choice, `did not move` and `declined`. The combat escape hop (`combat move use=escape skill=Teleport`) runs only with `combat.deliveryUpkeep` above 0 (dark). So a travel hop that worked leaves no info line; the attribution script reports the three nav counts as context, never as a verdict.
- Smoke (V, 06:05 EST, mechanics only, never counted): one seed, 90 virtual minutes, 275 wall s: clvl 7, `writes after start: 0`, Charged Bolt 562 kill lines from clvl 3, Frozen Armor 24 buff lines from clvl 5, Frost Nova 9 kill lines from clvl 6, Attack 200 (before clvl 3: `combat no bound attack skill, swinging the basic attack`). The smoke row still named the blizzard profile, which is how the cold profile was found.

## 3. Runs (V, worker host, 2026-11-29 06:10 to 06:54 EST)

Command (lab window, hidden lab slots 0 to 2, lockstep virtual clock, nice 19, under `tools/agentrun.sh sorcproof`):
`PG_DIR=<lab dir>/sorcproof PG_D2D_BIN=<fork bin>/d2d.devp29-b057d7dd-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=sorcproof tools/provingground/run.sh -id loadout.sorceress-example-early -class Sorceress -parallel 3 -out <lab dir>/sorcproof/early`.
d2d sha256 `3a73eca2fd7d` (the Paladin proof's binary, V `prov.d2d_sha256`); bot commit `28dbc8ba9` (V `prov.bot_commit`; no bot code changed on this branch). Hero: fresh, EARNED, no setup write. Table: `python3 -I docs/probes/sorcproof/attrib.py <lab dir>/sorcproof/early loadout.sorceress-example-early`. The row then had a 600 virtual minute budget and a 44 minute wall bound (the end of the lab window).

| seed | row status | writes after start (run ledger) | clvl reached | deaths | wall s |
|---|---|---|---|---|---|
| 11 | BLOCKED | 0 | 13 | 0 | 2647 |
| 12 | BLOCKED | 0 | 13 | 0 | 2647 |
| 13 | BLOCKED | 0 | 13 | 1 | 2647 |

BLOCKED (V runner line): "the bot run was cut before its virtual budget (no 'virtual run length reached' in its log): not judged". The wall bound stopped the bots at 432, 360 and 484 virtual minutes (minute lines; 8 to 11 per wall minute at 3 slots, not the 19 of the single-slot smoke), so the runner judged no assertion and its own `writes_after_start` is -1 (not judged). `d2cheat --ledger <early>/loadout.sorceress-example-early_Sorceress_<seed>.cheats.jsonl ledger --since-run loadout.sorceress-example-early_Sorceress_<seed>` prints `writes after start: 0`, exit 0, for all three.

| skill | delivery | seed 11 | seed 12 | seed 13 | lines present |
|---|---|---|---|---|---|
| Charged Bolt | damage, unit, tap (projectile) | 2017 kills (from clvl 3) | 2038 (3) | 2185 (2) | 3 of 3 |
| Ice Bolt | damage, unit, tap (projectile) | 553 (11) | 449 (11) | 538 (12) | 3 of 3 |
| Ice Blast | damage, unit, tap (projectile) | 195 (12) | 75 (13) | 149 (13) | 3 of 3 |
| Frost Nova | damage, self, tap (nova) | 42 (6) | 49 (6) | 56 (6) | 3 of 3 |
| Frozen Armor | upkeep, self, state (buff) | 180 buff lines (5) | 145 (6) | 189 (5) | 3 of 3 |
| Glacial Spike | damage, unit, tap | 0 | 0 | 0 | not learned (plan clvl 24) |
| Energy Shield | upkeep, self, state | 0 | 0 | 0 | never learned by sorceress_normal30 |
| Static Field | damage, self, tap | 0 | 0 | 0 | never learned; layout only |
| Teleport | move | 0 | 0 | 0 | not learned (plan clvl 18); see the attribution gap |

(The "from clvl" values come from the last minute line before the first line, so a skill can read one level early, e.g. Ice Bolt "from 11" when the plan buys it at 12.)

## 4. Verdict: nothing promoted yet

The bot's own lines show five example skills cast by an EARNED hero with zero writes in 3 of 3 runs (Charged Bolt, Ice Bolt, Ice Blast, Frost Nova, Frozen Armor: the projectile, nova and upkeep/state tuples). But the runner did not judge the runs (BLOCKED by the wall bound), so they are not GREEN by the Proving Ground's own rule and **no proven.json row was written** (card demo-sorc-promote stays open). To promote:

1. Next lab window (23:00 to 07:00 EST): rerun the early row, now 450 virtual minutes with a 90 minute safety cap (40 to 56 wall minutes at 3 slots), same command with `-out <lab dir>/sorcproof/early2`. Expected: the five skills above GREEN.
2. The full row `loadout.sorceress-example-fresh` (1800 virtual minutes, about 3 wall hours at 3 slots; its 330 minute cap leaves room) for Teleport: run it in the same window. Teleport can only turn GREEN if a combat move line appears (escape hop, dark behind `combat.deliveryUpkeep` (0)); a travel hop that moved logs at debug only. Proving Teleport on default knobs needs an info line for a successful hop in `internal/nav` (owner of that package), else it stays unprovable from the log.
3. Not provable with the shipped example at all: Glacial Spike before clvl 24 (beyond reach of a fresh hero in a lab window), Energy Shield and Static Field (never learned by the table), Blizzard and the ground tuple (not in the cold profile; it is in `sorceress/blizzard`, which a fresh hero does not play). Lightning and Chain Lightning: not attempted (avoid list, broken on this d2d).

## 5. Findings for other owners

- The default Sorceress profile id is ambiguous: `LookupProfile(sorceress, "")` answers `blizzard`, but a fresh hero plays `cold` (the plan table's `combat` key). Owner of `internal/combat` / the loadout design: say which one "the shipped example" is.
- A wall-bounded run is BLOCKED, never judged (`cmd/d2scenario`): size every proof row so its virtual budget ends well inside the wall bound at the planned parallelism.
- Teleport: no info line for a hop that moved (section 2).

## 6. Rerun, judged (V, worker host, 2026-11-29 07:07 to 08:45 EST): five skills promoted

No lab window applies (the user's grant of 2026-11-26 lifts it), so the wall bounds are now generous caps: early row 180 wall minutes, full row 600 (`mkscen.py`). Before the rerun, card nav-tele-info (TASK-1233, ship on) made the first Teleport hop that moved in a level log `nav teleport` at info (level attribute; later hops in that level stay debug, one line per hop either way, so the d22 hop counters keep their numbers; V `TestTeleportFirstHopPerLevelLogsAtInfo`); the Teleport assertion and `attrib.py` now accept that line or the combat move line, and `attrib.py` never counts a BLOCKED run.

Command (hidden lab slots 0 to 2 for the early row, 3 to 5 for the full row at the same time, lockstep virtual clock, nice 10, under `tools/agentrun.sh sorcproof2`): `PG_DIR=<lab dir>/sorcproof2/w-<row> PG_D2D_BIN=<fork bin>/d2d.devp29-b057d7dd-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=sorcproof2 nice -n 10 tools/provingground/run.sh -id loadout.sorceress-example-<row> -class Sorceress -parallel 3 -out <lab dir>/sorcproof2/<row>`. d2d sha256 `3a73eca2fd7d` (V `prov.d2d_sha256`), bot commit `34146c7ee` (V `prov.bot_commit`). Hero: fresh, EARNED, no setup write; `class-aware start ... combatProfile=sorceress/cold ... levelerBuild=sorceress_normal30` in every run (V assertion).

Early row `loadout.sorceress-example-early` (450 virtual minutes): all three runs JUDGED (row status RED only because Glacial Spike, Energy Shield and Teleport are in the same row and not reached). `writes after start: 0` in the runner's result and from `d2cheat --ledger <early>/loadout.sorceress-example-early_Sorceress_<seed>.cheats.jsonl ledger --since-run loadout.sorceress-example-early_Sorceress_<seed>` (exit 0) for all three.

| seed | row status | writes after start | clvl reached | deaths | virtual min | wall s |
|---|---|---|---|---|---|---|
| 11 | RED (judged) | 0 | 13 | 0 | 450 | 4804 |
| 12 | RED (judged) | 0 | 14 | 0 | 450 | 5876 |
| 13 | RED (judged) | 0 | 13 | 1 | 450 | 4175 |

| skill | delivery | seed 11 | seed 12 | seed 13 | verdict |
|---|---|---|---|---|---|
| Charged Bolt | damage, unit, tap (projectile) | 1961 kills (from clvl 3) | 2040 (3) | 2191 (2) | GREEN 3 of 3 |
| Ice Bolt | damage, unit, tap (projectile) | 688 (11) | 740 (11) | 456 (12) | GREEN 3 of 3 |
| Ice Blast | damage, unit, tap (projectile) | 200 (13) | 268 (13) | 110 (13) | GREEN 3 of 3 |
| Frost Nova | damage, self, tap (nova) | 49 (6) | 59 (6) | 54 (6) | GREEN 3 of 3 |
| Frozen Armor | upkeep, self, state (buff) | 187 buff lines (5) | 180 (6) | 176 (5) | GREEN 3 of 3 |
| Glacial Spike | damage, unit, tap | 0 | 0 | 0 | RED: not learned (plan clvl 24) |
| Energy Shield | upkeep, self, state | 0 | 0 | 0 | RED: never learned by sorceress_normal30 |
| Static Field | damage, self, tap | 0 | 0 | 0 | RED: never learned; layout only (no assertion in the row) |
| Teleport | move | 0 | 0 | 0 | RED: not learned by clvl 14 (plan clvl 18): section 7 |

(Counts are the attribution script's, over the whole log; the runner keeps at most 500 lines per pattern, so its own counts cap at 500.)

Promotion (card demo-sorc-promote, TASK-1232): rows in `data/capabilities/proven.json` for Charged Bolt, Ice Bolt, Ice Blast, Frost Nova and Frozen Armor (scenario `loadout.sorceress-example-early`, runs `_Sorceress_11/12/13`, `writes_after_start` 0, date 2026-11-29); `TestProvenRowsAreEvidenced` now wants them lifted to supported beside the Paladin four and keeps Glacial Spike, Energy Shield, Static Field and Blizzard experimental, Lightning and Chain Lightning unsupported. Delivery tuples proven: damage/unit/tap projectile, damage/self/tap nova, upkeep/self/state.

Not provable with the shipped example, no rows: Glacial Spike (plan clvl 24; the full row aims at clvl 18 to 20, U), Energy Shield and Static Field (never learned by `sorceress_normal30`), Blizzard (the ground tuple; only in the blizzard, lightning and fire profiles, which a fresh hero does not play), Lightning and Chain Lightning (the cold profile's avoid list, unsupported on this d2d).

## 7. Full row (Teleport): not reached, nothing to promote (V, worker host, 2026-11-29 07:08 to 17:08 EST)

`loadout.sorceress-example-fresh` (1800 virtual minutes, 600 wall minute cap), same command and binaries as section 6, slots 3 to 5, run beside the early row.

| seed | row status | writes after start (run ledger) | clvl reached | first minute at clvl 15 | deaths | minute lines | wall s |
|---|---|---|---|---|---|---|---|
| 11 | BLOCKED (cap at 1765 virtual min) | 0 | 16 | 807 | 0 | 1765 | 36026 |
| 12 | BLOCKED (cap at 1425 virtual min) | 0 | 16 | 718 | 0 | 1425 | 36022 |
| 13 | RED (judged, 1800) | 0 | 15 | 1112 | 2 | 1795 | 24757 |

- Teleport: no `nav teleport` line and no `combat move ... skill=Teleport` line in any run, because no hero reached clvl 18 (the plan's Teleport level). Two runs were cut by the 600 minute cap; the pace fell to about 2 to 3 virtual minutes per wall minute after the early row ended, against 8 to 12 before (U why: six slots plus the other agents' load). Even the judged run and the 1765 minute run stalled at clvl 15 to 16 for 700 to 1000 virtual minutes, so a longer row is not a fix: the stall itself is the blocker (finding for the leveler / farming owner: a fresh cold Sorceress plateaus at clvl 15 to 16 around 800 virtual minutes, V the minute lines above, cause U).
- The other skills repeat section 6 (Charged Bolt, Ice Bolt, Ice Blast, Frost Nova, Frozen Armor present in 3 of 3, writes 0), but only seed 13 is judged here; the promotion rests on section 6.
- Teleport stays experimental. Proving it on default knobs now needs a hero that reaches clvl 18 with zero writes: either the clvl 15 to 16 stall fixed, or a played save as the start (`pre.from_save`, not wired in the runner, S paladin proof section 4). The log side is ready (card nav-tele-info).

## 8. Per-skill status of the shipped example (sorceress/cold, sorceress_normal30)

| skill | status | why |
|---|---|---|
| Charged Bolt, Ice Bolt, Ice Blast, Frost Nova, Frozen Armor | PROVEN (row in proven.json) | section 6: 3 of 3 judged, writes 0 |
| Attack | already proven (generic row, Paladin) | used before clvl 3 here too |
| Teleport | not proven | not reached: plan clvl 18, heroes stall at 15 to 16 (section 7) |
| Glacial Spike | not proven | plan clvl 24 |
| Energy Shield, Static Field | not provable | never learned by sorceress_normal30 |
| Blizzard | not in the example | ground tuple only in the blizzard, lightning and fire profiles |
| Lightning, Chain Lightning | not attempted | the cold profile's avoid list, unsupported on this d2d |

## 9. Full row rerun after the route-guard fix (V, worker host, 2026-11-29 21:35 to 2026-11-30 03:25 EST, card sorcstall-rerun, TASK-1326)

Bot at main with the route-guard fix (TASK-1325, #1793). Lab d2d: `d2d.rebase-20261130-d7e6d776-linuxbuild` (the `didle/rebase-20261130` line of `tools/fork/current-line`; the earlier sections used devp29). Command (slots 0 to 2, seeds 11 to 13, lockstep clock, nice 10, `tools/agentrun.sh sorcproof3`): `PG_DIR=<lab dir>/sorcproof3/w-fresh PG_D2D_BIN=<that binary> PG_DATA=<lab dir>/data D2D_AGENT=sorcproof3 nice -n 10 tools/provingground/run.sh -id loadout.sorceress-example-fresh -class Sorceress -parallel 3 -out <lab dir>/sorcproof3/fresh`. Fresh EARNED hero, no setup write. All three ran the full 1800 virtual minutes (no cap hit: 16300 to 20400 wall s, 5 to 6 virtual min per wall min, host load about 11 at the end).

| seed | row status | writes after start | first min at clvl 13 / 15 / 16 | final clvl, xp | deaths | wall s |
|---|---|---|---|---|---|---|
| 11 | RED (judged) | 0 | 290 / 809 / 1275 | 16, 252730 | 0 | 20407 |
| 12 | RED (judged) | 0 | 362 / 918 / 1651 | 16, 223358 | 8 | 19814 |
| 13 | RED (judged) | 0 | 289 / 762 / 1499 | 16, 240405 | 0 | 16323 |

- (a) The stall is gone: clvl 15 is reached at minute 760 to 920 and clvl 16 at 1275 to 1650, and 223k to 253k xp after 1800 minutes (164k, 148k, 168k at minute 700, against the old 44k per 700 min, about 3.5 times). No hero reached clvl 17 or 18. The xp rate at clvl 16 is low (seed 11: 214k at minute 1200, 234k at 1500, 253k at 1794, roughly 60 xp per minute), so a longer row is not the fix either; the Teleport level (18) is out of reach on these defaults (cause U: the farm areas at clvl 15 to 16 give little xp).
- Catacombs 4 survival is NOT judged: no run ever entered level 37 (the minute lines show areas 1 to 10, 13, 17, 26 to 31 only; Outer Cloister 27 and Barracks 28 are the deepest places, 6 to 28 minutes). Deaths: 0 in seeds 11 and 13, 8 in seed 12 (one at clvl 10 in area 4, two in area 1, four at clvl 15 in area 27, one in area 3). Four deaths in 19 minutes of Outer Cloister is a build finding for a fresh 63-mana cold Sorceress, not a Catacombs result.
- (b) Teleport: 0 `nav teleport` lines and 0 `skill=Teleport` lines in the three logs (it needs clvl 18, not reached). The assertion for Charged Bolt, Ice Bolt, Ice Blast, Frost Nova and Frozen Armor passes again in 3 of 3 (section 6 stands). Glacial Spike (plan clvl 24), Energy Shield and Teleport are RED. No promotion row: Teleport is not proven.
- Follow-up needed (leveler/farming owner): why a clvl 16 Sorceress stays in the farm areas 4 to 9 and 13 and never takes the Catacombs walk the route-guard fix unblocked, and the Cloister death cluster (four deaths) in seed 12. This card does not fix it.

## 10. Full row rerun on main with link-wait and points-not-spent fixes (V, worker host, 2026-11-30 11:23 to 23:31 EST, card sorcproof4, TASK-1292)

Author: Claude (live agent sorcproof4). Bot commit `79659a19b` (main with #1841 Sorceress floor, #1845 link-wait danger abort, #1846 points-not-spent; bot_sha256 `474a0be4ebd8`), lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild` (sha256 `6a0e3d85afb0`). Command, one seed at a time (`-parallel 1`), lockstep clock, `nice -n 19`, under `tools/agentrun.sh sorcproof4`, load checked before each seed (3.8, 10.3, 7.3): `PG_DIR=<lab dir>/sorcproof4/w-fresh PG_D2D_BIN=<that binary> PG_DATA=<lab dir>/data D2D_AGENT=sorcproof4 nice -n 19 tools/provingground/run.sh -id loadout.sorceress-example-fresh -class Sorceress -seed N -parallel 1 -out <lab dir>/sorcproof4/fresh`. Fresh EARNED hero, no setup write. Section numbers below are minute lines of the bot log (about one per virtual minute).

| seed | row status | writes after start | minute line at clvl 13 / 15 / 16 / 17 | final clvl, xp | deaths | wall s |
|---|---|---|---|---|---|---|
| 11 | RED (judged) | 0 | 318 / 825 / 1469 / - | 16, 237665 | 1 (clvl 14, Underground Passage 1, boss Dire Spell the Grim) | 17468 |
| 12 | RED (judged) | 0 | 306 / 873 / 1529 / - | 16, 233606 | 0 | 17581 |
| 13 | RED (judged) | 0 | 257 / 757 / 1241 / 1586 | 17, 276852 | 0 | 8252 |

`writes after start: 0` is the runner's `no_writes` assertion (ok) for all three; each cheats ledger holds only the `runstart` line (V).

- Teleport NOT proven: no hero reached clvl 18 (best: seed 13, clvl 17 at minute line 1586); 0 `nav teleport` and 0 `skill=Teleport` lines in all three logs. Glacial Spike (plan clvl 24) and Energy Shield stay RED. Nothing is promoted, `docs/skill-proof-matrix.md` is unchanged (`gen.py --check` clean).
- `points not spent`: 0 lines in all three (U whether the fix is the cause; the earlier runs' counts were not recorded).
- Link-wait `ended by <reason>` lines: seed 11 190 `linked`; seed 12 82 `linked`, 27 `hostile near`, 11 `life low`; seed 13 43 `linked`. So the danger abort fires (seed 12), V from the log counts.
- Barracks arrivals (`Entered Barracks`): 8, 39, 7. Catacombs: only seed 13 entered (12 `Entered Catacombs Level 1` lines, areas up to 35 seen), the first Catacombs entries seen in this series; clvl 17 was reached there. Seeds 11 and 12 stayed in areas up to 28. tp scroll at the end: hastp true in all three; minutes without a town portal scroll: 240, 127, 26.
- Cause of the slow Teleport level remains U: xp per minute at clvl 16 is low in the farm areas; seed 13's Catacombs walk gave the best result (276k xp in 1586 min vs 234k to 238k).
- Not done: per-skill attribution rows (`docs/probes/sorcproof/attrib.py`) and the tome count were not run; the earlier five promoted skills are unchanged.

## 11. CHEATED clvl 30 row for the late skills (V, worker host, 2026-12-01 06:25 to 07:49 EST, card skp-sorceress-cold, TASK-1292)

Author: Claude (live agent skp1292). User decision 2026-12-01: Teleport stays at plan clvl 18; every skill is confirmed in the Proving Ground, with a CHEATED hero where the table does not reach the skill in time. New row `loadout.sorceress-blizzard-late-cheated` (`tools/provingground/scenarios/loadout.json`): fresh hero, SETUP before the run start (clvl 30, points spent by the table `sorceress_blizzard_endgame90` through `cmd skillpt`, a Tome of Town Portal), ledgered, tag CHEATED (docs/probes/test-characters.md). MECHANICS ONLY: it says what the bot casts from that state, never balance, pace or what a played hero reaches. Command per seed (one at a time, `nice -n 19`, `tools/agentrun.sh skp1292`, load 13 to 14): `PG_DIR=<lab dir>/skp1292/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=skp1292 nice -n 19 tools/provingground/run.sh -id loadout.sorceress-blizzard-late-cheated -class Sorceress -seed N -parallel 1 -out <lab dir>/skp1292/out`, 120 virtual minutes, bot at this branch. The Proving Ground uses a headless lab d2d slot, not a game.exe instance.

| seed | writes after start (`d2cheat ledger --since-run`) | Glacial Spike kills | Ice Bolt kills | Blizzard kills | Frozen Armor buff lines | Teleport lines |
|---|---|---|---|---|---|---|
| 11 | 0 | 35 | 375 | 29 | 32 | 0 |
| 12 | 0 | 41 | 434 | 23 | 32 | 0 |
| 13 | 0 | 11 | 658 | 26 | 27 | 0 |

- Glacial Spike: cast and killing in 3 of 3 (counts are `combat kill ... last_skill=Glacial Spike`). Mechanics proven on a CHEATED hero; it does not say a played hero gets there.
- Ice Blast: 0 kills in all runs although the table buys 12 points: the blizzard bands rank Glacial Spike above it and Ice Bolt takes over at 0 mana, so it is never the last cast. The cold profile (`profiles.json`, the default for `sorceress_normal30`) no longer lists Ice Blast or Glacial Spike in its attack bands either (only Blizzard, Charged Bolt, Ice Bolt), so under the current table the earlier Ice Blast rows (section 6, an older profile) are the only evidence. The assertion was dropped from the new row.
- Teleport: NOT proven, 0 `nav teleport` and 0 `combat move ... skill=Teleport` lines in 3 of 3. Findings: (a) hero mana reads 0 to 2 almost every minute (the table puts nothing in Energy and the bot spends all mana on Ice Bolt), a hop needs 24 and the navigator waits up to 40 s, then walks; (b) the hotkey map is not applied for this hero (`hotkeymap: bind slot 3 (Book of Townportal): ... skill "Book of Townportal" not known`, also with a tome given), so the Fighter may have no verified Teleport key (U: not read back). Either one blocks the hop; which one is U. Not provable from the log until a hero with mana and a bound key exists (next step: a mana source in the row, such as energy points in a non-played profile or mana potions, and a read of the Teleport key).
- Energy Shield, Shiver Armor, Chilling Armor: not provable by any row: no Sorceress build table learns them (Shiver and Chilling are only alternatives in buff group 1 behind Frozen Armor, Energy Shield is group 2). Written reason, no row.
- Proposed `proven.json` rows (not written, the promote card owns them): Glacial Spike, scenario `loadout.sorceress-blizzard-late-cheated`, runs `_Sorceress_11/12/13`, writes 0, CHEATED setup: only if the promote card accepts CHEATED evidence for mechanics rows.
