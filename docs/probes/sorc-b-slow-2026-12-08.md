# Why Sorceress 2722 (sorc-b) was slow: the life-100 road guard (card sorcbslow, 2026-12-08)

> status: current (2026-12-08 08:10 EST). Diagnosis from copied logs only, no code change, nothing run. Tags: V = read from the run's own files (bot.log, copied from the M4), S = derived from V lines, U = not shown.

## Verdict
V: Sorceress 2722 (row `level.fresh-andariel-sorc-b`, table `sololeveling_sorceress_leveling`) lost about 1800 game minutes because the SoloLeveling stat order leaves her with max life 51 at clvl 12 and 89 at clvl 16, and the admission road `underground_passage` (areas 10 and 5, caster `minMaxLife` 100, `internal/plandata/admission.json`) refuses her until max life 100. That road leads to Dark Wood (Cain scroll) and the route to the Catacombs, so both stalled. Life 100 came at clvl 17 (game minute 1959); everything after that moved at normal speed.
V: the sorc-a run 2720 (`sorceress_normal30_atk`) had max life 168 at clvl 13 and never met the guard (0 refusals).

## The two rows differ in one thing
V `tools/provingground/scenarios/levelfresh.json`: `level.fresh-andariel-sorc-a` and `-sorc-b` have identical knobs (`quests.board` 1, `resource.pointsDecisions` 1, `resource.gearDecisions` 1, `boss.retreat` 1), driver, taps and seeds. The only difference is `trigger.build: sololeveling_sorceress_leveling` on b. The brief's "gear score on" is not what the row changes: gear decisions are on in both arms (U whether the build changes the gear scoring; nothing in the log shows it). The build changes the stat and skill table: V `build-sololeveling_sorceress_leveling.json` follows the SoloLeveling stat targets "energy 50, strength 48, vitality 165 ..." (first unmet target gets each 5 points): energy from clvl 2, strength next, vitality only from clvl 13.

| clvl | 2720 max life / mana (V minute lines) | 2722 max life / mana |
|---|---|---|
| 5 | 70 / 43 | 44 / 73 |
| 9 | 124 / 51 | 48 / 81 |
| 12 | 147 / 57 | 51 / 87 |
| 13 | 168 / 59 | 56 / 89 |
| 16 | 191 / 65 | 89 / 95 |
| 17 | 202 / 67 | 100 / 97 |
| 18 | 223 / 69 | 121 / 99 |

## Per-area timeline of 2722 (game minutes, V `minute` and `area summary` lines)
| span (game min) | clvl | where | what happened |
|---|---|---|---|
| 0 to 54 | 1 to 5 | Blood Moor, Cold Plains | Den of Evil done at minute 54 (2720: 53) |
| 54 to 150 | 5 to 9 | Burial Grounds, caves | Blood Raven done at 150 (2720: 178); 2722 was even ahead here |
| 150 to 1959 | 9 to 17 | Stony Field 1443 min of the run's 2300, Cold Plains and Black Marsh the rest | the stall, below |
| 1959 to 2160 | 17 to 18 | Dark Wood, Catacombs 1 to 3 | Cain split at minute 1953 (dmin 1803; 2720: 49), Catacombs pay 930 to 1030 XP/min |
| 2160 to 2300 | 18 | Catacombs 4 | Andariel tapped, hero died once |

The stall, step by step:
- V 05:21:06 EST (game minute 150): the first line `route guard (life 100 needed for the underground_passage road (max life 48))`. 1412 lines carry that text over the run, 256 `step refused ... route_closed`, 928 in the first count of the board file.
- V the farm picker (`internal/bot/plan_farmband.go` band `catacombs`, window clvl 13 to 21) chooses Catacombs 1 every cycle, the route guard bans it (`area skipped ... reason gate`, `target skipped: the route crosses a banned area`), and the picker falls to Stony Field ("farm band stony_field: 627 XP/min", `Stony Field` is the fallback of last resort).
- V area summary totals for Stony Field: 328 visits, 1443 min, 197,348 XP = 137 XP/min. The same run measured Catacombs 1 at 972, Catacombs 2 at 1030 and Catacombs 4 at 963 XP/min once she got in. 2720 averaged 924 XP/min in Catacombs 1 and 5510 in area 33 (S: the Catacombs door).
- V each Stony Field visit ends in 2 minutes (`area cleared`, 400/401 points, `run finished`), then a save point (`relaunch reason savepoint`, 81 `newgame`, 147 `savepoint` relaunches in the run), walks to town, and the picker asks again. 493 town arrivals, 252 town minutes with no XP. That loop is the lost time: the area is cleared each cycle and the planner offers it again with nothing else eligible (S: `farm: restricted pick empty` shape).
- V quest side: `search_for_cain/scroll` needs Dark Wood (area 5, a road area), so the chunk started only at 07:25:49 EST, 28 seconds of wall clock before life reached 100. Cain's split is minute 1953.

## The deaths (4, all V `death autopsy`)
| # | EST | where | clvl, max life | killer | note |
|---|---|---|---|---|---|
| 1 | 05:33:57 | Cave Level 1 | 12, 55 | Dark Ranger x5 at 6 to 11 tiles | life 55 vs ranged pack; mlvl 4 (gap -8), so it is the life pool, not the zone; belt 6 hp 2 mp, merc alive |
| 2 | 07:35:53 | Catacombs 1 | 17, 110 | Tainted (mlvl 11) | mana 3 percent, belt 0 mp, 3 hp potions left |
| 3 | 07:36:00 | Catacombs 2 | 17 | Tainted, 22 hostiles within 2 tiles | corpse-run chain: walked on to Catacombs 3 with 1 potion drunk in the minute; 7 seconds after death 2 (the route guard line says `open` here) |
| 4 | 07:45:53 | Catacombs 4 | 18, 121 | Andariel (boss) | mana 18 percent, belt 0 hp, 6 potions in the last minute, mlvl gap -6; ran the first Andariel tap with 121 life |
Deaths 2 to 4 are the same cause as the stall in a second form: the 17/18 hero arrives at the Catacombs with life 110 to 121 (2720 had 223 at the same level) and mana-starved (V `mana_starved` in every planner shadow line).

## What the gear score row changes
Not the cause. U whether the SoloLeveling table also changes the gear scoring; the log shows equal gear-decision knobs and 2722 wearing the same class of kit at clvl 15 (V zone entry line: def 59, block 8). The table's stats are the lever: energy first (mana 73 at clvl 5 vs 43) and strength 48 before vitality 165.

## Proposed fix card
`sorcvit` (TASK-18200 style, owns `internal/plandata/build-sololeveling_sorceress_leveling.json`, `docs/probes/`): reorder the table's stat rows so max life reaches 100 by about clvl 8 (the road floor) and 190 by clvl 15 (vitality before the energy 50 and strength 48 targets, keeping the SoloLeveling skill order), or alternatively make the `underground_passage` caster floor read the build's vitality plan. Verify on seeds 2720 to 2723: Cain split under minute 250 and Catacombs by clvl 13; compare against 2720 (Andariel 76 to 82 minutes) before the row counts. Class- and build-specific: the data lives in that build JSON; no Go change needed.

## Not shown
- U whether 2722 finishes the Andariel kill: this copy stops at 07:57 EST (game minute 2319, clvl 18, 4 deaths); no `results.json` yet.
- U why the Stony Field farm is offered instead of a lower-level filler once the five fields are cleared; the picker log shows only the guard refusals.
- Copied logs live in `~/.cache/tick/sorc2722/` and `~/.cache/tick/sorc2720/` on the dev box (outside git).
