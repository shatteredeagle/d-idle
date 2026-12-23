# Why Sorceress ND6110 never fought Andariel: the cause of lab card sorcdoor1 (card sorcdoor1study, 2026-12-23)

> status: current (2026-12-23). Doc only, nothing edited in code or data, no live game. Tags: V = read in this study (a log streamed with `zstdcat | grep`, or a file read, or a command run; the source is named), S = derived from V lines by arithmetic, U = not shown. Target: classic 1.14d. The run: earned row `level.fresh-andariel-sorc-b`, seed 6110, Fire Ball Sorceress, build `sololeveling_sorceress_leveling`, bot tip 1c2f70fda2, `writes after start: 0`, verdict VOID (no boss decision for Andariel in 4000 game minutes). Log files are in the run cache (`night-2026-12-18-L/SXND6110/level.fresh-andariel-sorc-b-6110/out/`: the `*.bot.log.zst`, the `*.taps.log`, the result json, `effcfg.json`). Every count below was produced by streaming the zstd log; nothing was decompressed to disk (an 8 MB filtered extract of the key lines sat in the session scratch directory only).

## Verdict

None of the three suspects (door handling, kit gate, the Catacombs Level 1 death loop) dominates, and none of them is why Andariel was never fought. Two things are the cause, and the second is the measured event itself:

1. V: **The caster life-100 road floor kept the hero out of the Catacombs road for the first 1901 of 3972 game minutes (48%).** The `underground_passage` road (areas 10 and 5, caster `minMaxLife` 100) refuses a hero under 100 max life; this table first reaches 100 at clvl 17 (S/V below). 1359 of those minutes were spent clearing Stony Field at 80 to 140 XP/min, 685 of them stuck at clvl 16 with max life 97 (three points short). This is the same finding as `docs/probes/sorc-b-slow-2026-12-08.md` (seed 2722, "about 1800 game minutes lost"); it was kept as is by card sorcfaith (BACKLOG, TASK-20200: faithful table restored byte for byte, vit-first kept as our variant).
2. V: **The stand-in player stopped asking for Andariel at game minute 940, long before the road opened.** The scenario's tapper tapped Start on `sisters_to_the_slaughter/andariel` 40 times between minute 290 and 940; every one was parked within about 5 wall seconds because the first step ("Go to Catacombs level 4") was refused by that same life-100 floor; the 40th Stop used the tapper's hard cap `tapStopHardMax` (`cmd/d2scenario/tap.go:78`), after which `skipped()` is true for the rest of the run (`tap.go:168-171,187`). The road opened at minute ~1925 (max life 108 at clvl 17). From then on 2000 minutes passed with no Start tap for Andariel, so the board never offered the fight to the bot. The board never auto-starts a risky word (`internal/bot/actgate.go:117`, comment of `gateOverWall`), and Andariel read "risky" the whole time.

So the 293 (285 counted here) "act gate met over the margin wall: the boss may start" lines do not mean the bot decided anything: they are board readiness annunciations (`internal/bot/actgate.go:143`), and the decision to start is the player's tap.

What the card's reading (U: "the hero cycled through Catacombs Level 1, deaths and door loops on the way down, never got to the Andariel floor") gets wrong: the door lines are 97% successful and cheap (about 1% of the time), the Catacombs Level 1 farm is the goal `reach_level` ("reach:30") filling time because nothing started the quest, and the deaths are real but 9 of 16 in 1760 Catacombs minutes. See sections 4 to 7.

## 1. Run facts (V)

- Result json: `virtual_min` 4000, `budget_min` 4000, `wall_sec` 22981, status VOID, `no_writes` ok, only `boss_killed` Andariel failed (result json `asserts`). Row definition: `tools/provingground/scenarios/levelfresh.json` (trigger goals `reach:30`, driver `board-taps`, `tap_quest` den, burial grounds, cain, forgotten tower, tools of the trade, sisters to the slaughter; `quests.andarielGateLevel` 0; `leveler.gearScore` 1; budget 4000 virtual min, stop on `boss_killed`).
- `ARM.txt`: cell ND, treatment knob `bot.deathPauseResumeMin=30`, effcfg confirms source `env D2SCEN_KNOBS`. 0 lines "paused after too many deaths" and 0 "death spiral" in the log, so the knob never acted (V).
- Log: 1,543,120 lines; 3972 "minute" lines (the 4000 game minutes), last one clvl 21, 25,312 kills, 16 deaths, 256 restarts (V).
- Goal: all 3972 minute lines say `goal=reach_level` (V). Boss actions: `boss view`/`boss phase` only for Blood Raven (killed, minute ~290); nothing for Andariel (V).

## 2. Timeline of the 4000 minutes (a)

Counts are per "minute" log line (one per game minute; V). Max life is the `maxLife` field of the same line.

| minute lines | clvl | max life | where (top areas) | xp/min | deaths so far |
|---|---|---|---|---|---|
| 0-249 | 1-10 | 40-49 | Cold Plains 81, Cave 1 66, Stony Field 35, Blood Moor 31 | 258 | 4 |
| 250-499 | 10-13 | 49-64 | Cold Plains 85, Stony 74, Cave 1 61 | 206 | 5 |
| 500-749 | 13-14 | 64-75 | Stony 155, Cave 1 56 | 170 | 5 |
| 750-999 | 14-15 | 75-86 | Stony 234 | 140 | 5 |
| 1000-1249 | 15-16 | 86-97 | Stony 242 | 113 | 5 |
| 1250-1499 | 16 | 97 | Stony 239 | 80 | 5 |
| 1500-1749 | 16 | 97 | Stony 238 | 81 | 5 |
| 1750-1999 | 16-17 | 97-108 | Stony 146, Catacombs 2 25, Catacombs 1 22 | 155 | 6 |
| 2000-2249 | 17-18 | 108-119 | Cat 1 91, Cat 3 81, Cat 2 52 | 326 | 7 |
| 2250-2499 | 18-19 | 119-130 | Cat 1 91, Cat 2 68 | 256 | 9 |
| 2500-2749 | 19 | 130 | Cat 1 125, Cat 2 84 | 224 | 10 |
| 2750-2999 | 19-20 | 130-141 | Cat 1 106, Cat 2 71, Cat 3 49 | 221 | 10 |
| 3000-3249 | 20 | 141 | Cat 1 141, Cat 3 42 | 125 | 12 |
| 3250-3499 | 20 | 141 | Cat 1 127, Cat 3 57 | 169 | 13 |
| 3500-3749 | 20-21 | 141-152 | Cat 1 129, Cat 3 69 | 218 | 16 |
| 3750-3971 | 21 | 152 | Cat 1 117, Cat 3 44 | - | 16 |

Phase split (S, from the same lines):
- Max life under 100: 1901 minutes (48%): Stony Field 1359, Rogue Encampment 112. The first minute with max life 100 or more is line 1901 (clvl 17). First minute in a Catacombs level: line 1925, 21:48 wall (V).
- Max life 100 or more: 2071 minutes (52%): Catacombs 1/2/3 = 1760 (949 / 426 / 385), Rogue Encampment 176.
- Steps over the whole run (`step` field): Fighting in Stony Field 1299, Fighting in Catacombs Level 1 915, Fighting in Catacombs Level 3 363, Level 2 252, Walking to Catacombs Level 1 139 and Level 3 125, Fighting in Cold Plains 131, Cave 1 122, Chores in town 189 in all; Rogue Encampment (area 1) 288 minutes. Walking steps in total 335.
- XP per minute in the Catacombs reached 326 at clvl 17-18 and 125 to 220 at clvl 20; the farm band's own text claims "about 600 XP/min" (`planner` line `why`, `internal/bot/plan_farmband.go`, tagged U there). The 16-17 plateau at 80 XP/min is the Stony Field band at clvl 16.

How the farm picker behaved while max life was under 100 (V, `farm picker` lines): the candidate list is ordered Catacombs 1, 3, 2, Tamoe, Black Marsh, Stony Field; the guards string reads `early10=life 100 needed for the underground_passage road (max life 87); early5=...` and excluded areas 10 and 5 (`internal/bot/routeguard.go:379-384`, `internal/bot/earlyroute.go:108`, floor in `internal/plandata/admission.json:5`, caster `minMaxLife` 100, `evidence_ref` "single incident: needs seed set"). The only open candidate was Stony Field.

Reachability arithmetic (V, command run in this study: `go run ./cmd/reachcheck`): `FAIL table sololeveling_sorceress_leveling: admission road underground_passage (caster) needs max life 100 by clvl 8: first met clvl 17, life at clvl 8 = 47`. The vit-first variant reads `OK ... first met clvl 7`. `internal/reach/known_flags.txt:133` lists this as a known flag and line 4 says "faithful SoloLeveling: gate under review (card sorcfaith)". The road's caster `minLevel` is 8, so the table opens the road nine levels late.

## 3. Why "act gate met" never became a boss run (c)

What the 285 lines are (V, `internal/bot/actgate.go:114-147`): `gateOverWall` lifts a "too hard" margin word to "risky" when the act gate row is met, so that a Start tap can start it; the comment states "Auto-start is untouched: it takes safe words only". The log line is written when the sentence changes. Sentences (V, counts): 99 "hard fight ... meet the act gate ... risky", 95 "short of potions, hard fight ...", 14 and 13 with a dead merc, 13/10/8/8 with "N levels under the recommended 11" or no merc. All 285 name `sisters_to_the_slaughter/andariel`; first 18:40:31, last 00:47:46 wall.

The kit gate never held Andariel: the board's gate flipped "unmet: gate_potions: carry 0 healing potions of the 1 the boss wants" to "met" 8 times, each within 2 to 19 wall seconds (V, 8 unmet/8 met lines, `actgate.go` `logGate`). 118 "kitgate-trip" lines (levels 9 to 21, 115 of them "mana potions 0/1 no mana potion", gold before the trip 504 to 3075, median 2370) are town trips for mana potions that a caster burns ("combat out of mana: backing off" 4140 lines; "Minor Mana Potion" bought 2717 times). They cost minutes in town (Rogue Encampment 288 minutes in all, 7%), not the boss.

What happened after each "may start" (V, `*.taps.log` and the `quest board` log lines):
- The tapper (`cmd/d2scenario/tap.go`) taps Start when the board offers a startable chunk. Andariel was tapped 40 times (minutes 290 to 940, 8 per hour of virtual time, taps at 290-376, 438-525, 589-679, 744-828, 853-940).
- Each tap: `quest board: accepted sisters_to_the_slaughter/andariel`, then within about 0.5 wall seconds three `task step quest.sisters_to_slaughter/to-catacombs` results (`retry`, `retry`, `blocked`, kind `danger`, err `refused (route_closed): area not allowed now: Underground Passage Level 1 (10): route guard (life 100 needed for the underground_passage road (max life 50|53|64|75|86))`), then `quest board: parked ... gave up after 3 tries: needs_attention: ... too weak for Go to Catacombs level 4; 3 failed attempts in 1h30m0s`, then the tapper's Stop (`tap stop andariel`). 167 `to-catacombs` log lines in all (80 retry, 40 blocked, 40 parked, 7 holds), all between 19:01 and 19:57 wall; the max life at the refusals took the five values 50, 53, 64, 75, 86 (16/22/31/31/25 lines).
- Code: the refusal is the walk-time hop guard (`internal/bot/routeguard.go`, `earlyRouteCheck` `earlyroute.go:105-108`); the executor counts a run fault of kind danger as a strike "too weak for" (`internal/task/executor.go:665`) and parks the group after `MaxDeaths` strikes (`executor.go:254-270`, `MaxDeaths` 3 at `:71`). `internal/task/gate.go:402-405` says the early road must be "a hold, never a strike" (Questy bed 2026-11-25), and `internal/bot/boardrefusal.go` and `questboard.go:1034-1040` turn a coded transient refusal into a board hold. The log shows both paths ran (7 "quest board: hold route_closed" lines, a note that is logged once per change) but the park still happened 40 of 40 times. U: why the hold branch loses to the executor's 3-strike block for a refusal from inside a step (the strike is taken in `handleRunFault`, `executor.go:664-667`, before the board sees the result).
- The tapper's budget: `tapRetryMax` 8 Stops, re-armed once per virtual hour or on a level up (`tap.go:206-236`; 4 re-arms in the log at 19:15, 19:26, 19:40, 19:49 wall), capped at `tapStopHardMax` 40 per chunk and run (`tap.go:77-78`, same value at the pin: `git show 1c2f70fda2:cmd/d2scenario/tap.go`). After the 40th Stop the log only says `not startable sisters_to_the_slaughter/andariel: state ready readiness "risky" why "" (stopped after a park: skipped for now)` (21 lines, the last at 00:59:32), the tapper's own `logWhyNot` (`tap.go:471-495`).
- Result json `taps`: 99 taps in all, 40 `start andariel` and 40 `stop andariel`, the last Start at minute 940; other taps are den, Blood Raven, Malus, Countess and the Cain chain (the last tap at minute 1924, `start report`).

Consequence (S): even if the Catacombs loop had been perfect, no fix in the Catacombs could have produced an Andariel attempt in this run, because no Start tap existed after minute 940. Whether a Start tap at minute ~1925 (max life 100) would have gone through the road, the Catacombs 1 to 3 doors and the Andariel fight is U: never tried.

Also (V): the board's readiness for Andariel is computed from the destination's early road (`not ready: early road (level 11 needed for the act1_cathedral_catacombs road (clvl 10))`, tap log 18:57) but not from the Underground Passage hop the walk must take, so the chunk read "ready, risky" while the first step was bound to fail (U that this is by design; `gate.go:402` suggests the intent was a hold on the field step).

## 4. Why 256 new games, and what a relaunch resets (b)

Counts (V, `relaunch` lines): 256 `newgame`, 249 `savepoint`, 1 `chicken` (the "relaunchBy" the card quotes). Codes in `internal/bot/relaunch.go:13-19`.

- `newgame` 248 times with `cause=from=farmreset.go:291`: that line is the shared `newGameRun` inside `tryFreshGameDiff` (`internal/bot/farmreset.go:285-291`, `internal/bot/observe.go:322-331`), not a farm reset: the callers are, by the log text before each one (V): 224 "Starting a fresh game" (`noTarget`, `internal/bot/goal.go:1350-1381`: every eligible area is cleared, banned or skipped in this game, so go home and start a game), 16 "corpse: abandoned, resetting" (one per death, `internal/bot/corpsereset.go:100-134`), 1 "farm reset" (`farmreset.go`), 3 "everything worth farming is cleared" (`task.go` `freshGameToLevel`); about 4 unattributed (U). 8 more `newgame` are `loop.go:796` (the failsafe ladder step 3 "no progress", `loop.go:796`).
- `savepoint` 249 times (`internal/bot/savepoint.go:148`, every `bot.savePointMin` 20 game minutes, default; `bot.savePointInPlace` 0 so it is a real Save and Exit, V effcfg). It carries the level in the cause (`level=16` 52 times, `level=20` 59, `level=19` 35, ...).
- The pairing (V, S): 215 of the 249 savepoints are followed within one game minute by a `newgame` ("Starting a fresh game": `state recovering -> in_town`, the log of 21:30:03 to 21:30:08 shows it). Mechanism (read in code, V for the code, U for the exact sequence in every case): the savepoint (`savepoint.go:164`, `task.go:471`) calls `syncTaskGame` only, not `forgetGame` (`goal.go:242`), the loop's `cleared` set survives the Save and Exit, and `noTarget` then sees "no eligible area is left in this game" and starts another game. In the sample the area was already done before the savepoint ("Area done, returning to town", Black Marsh skipped, Tamoe banned), so the fresh game would have come anyway; the savepoint adds one extra relaunch to each cycle.
- Game lengths (S): games that began with a `newgame` hold 3505 game minutes in all (about 13.7 per game); games that began with a savepoint hold 434. So the loop is: fresh game, clear the picked areas in about 14 minutes, area done, savepoint, fresh game.

What a relaunch resets (V from `wp: used` lines and the character state): the character keeps its level, experience, items and quest flags (the minute lines carry clvl 21 and xp 724,425 at the end across 256 restarts); the hero starts in Rogue Encampment (area 1), the areas respawn and the loop's per-game memory is forgotten. It does not reset to the top of the dungeon: the waypoint puts it back, `wp: used 1 -> 35` (Catacombs 2) 133 times, `1 -> 4` (Stony Field) 115, `1 -> 32` (Inner Cloister) 52. The cost is the walk from the waypoint: "Walking to Catacombs Level 1/3" 264 minutes (6.6%) and the town visit, plus the stale-state "no tick for=88s" stalls around the Save and Exit (604 `invariant no-state-read` lines, 282 of them in a Catacombs fight, 196 in Stony Field; likely the re-entry window, U). The relaunch rate is not what keeps the hero from Andariel: the same hero, same relaunches, would have walked to the Andariel level if the quest had been started (the walk from Inner Cloister is the one the hero already did 264 minutes of).

## 5. The door lines (d)

Where emitted: `nav: the gate is cut off by a door, opening it` is `internal/nav/gatedoor.go:112` at the start of `useDoorAt`, before the walk; `nav: door used` is the click that follows; the retry bound is `maxDoorTries = 2` (`gatedoor.go:19`, per door via `doorTried`). V counts: 925 "cut off by a door", 900 "door used", 24 "gate door walk interrupted" (a fight or retreat stopped the walk, `gatedoor.go:121`), 0 "could not reach the gate door", 684 "obstacle on the way to the gate: a door" (the discovery line, same doors). First line 21:47:20 (the first walk through Monastery Gate after the road opened), last 01:02:17.

Was the door ever opened? Yes: 900 of 925 (97%), the click came 0.3 wall seconds after the line at median (max 3.5 s), so about 3 game seconds at the run's pace of 10.4 (result json `prov.pace`, S). Doors per game: 163 games had a door line, median 5 and 12 games over 10, the top one 38; the same door in the same game at most 4 times, 872 of 896 (game, door) pairs once. 71 distinct (level, door) cells; the top are the Catacombs 1 doors (to level 34 at 130,280: 100 lines; 34 at 200,250: 93) and Catacombs 3 doors (to 36 at 90,220: 99). Cost (S): 925 doors times about 3 game seconds is about 46 game minutes, 1.2% of the run. A Catacombs door is a door the hero must open every game because every game is new; it is a nuisance of the relaunch rate, not a loop.

`internal/nav/gatedoor.go` is the only path of lab card sorcdoor1 (TASK-75512); this study says the door code is not where the cause is, so that card should be retitled or closed (see section 9).

## 6. The 16 deaths (e)

V, `death summary` and `death autopsy` lines (the autopsy is the line before each death). Wall time is the run's clock (start 18:40).

| # | wall | clvl | area | killer | doing / belt at death |
|---|---|---|---|---|---|
| 1 | 18:46 | 6 | Cave Level 1 | Dark Ranger | quest fight (level up to 7), 2 hp 3 mp |
| 2 | 18:51 | 8 | Cave Level 1 | Skeleton | on a town trip, 0 hp potions |
| 3 | 18:57 | 10 | Stony Field | Carver | fighting, belt 0 hp, 4 potions drunk in the minute |
| 4 | 18:57 | 10 | Stony Field | Ghostly Moon Clan | fighting, 1 hp potion |
| 5 | 19:19 | 12 | Stony Field | Dark Ranger | fighting, 1 hp, 4 mp |
| 6 | 21:47 | 17 | Jail Level 2 | Death Clan | walking to Catacombs 1, 8 hostiles |
| 7 | 22:00 | 17 | Catacombs 1 | Moon Hack the Slasher (unique) | 7 hostiles, 3 hp 4 mp |
| 8 | 22:28 | 18 | Catacombs 1 | Tainted | 5 hostiles, 1 hp |
| 9 | 22:31 | 18 | Catacombs 1 | Sin Call the Shade (unique) | 8 hostiles, mana 37% |
| 10 | 22:42 | 19 | Catacombs 1 | Tainted | 19 hostiles, 6 hp 6 mp |
| 11 | 23:49 | 20 | Tamoe Highland | Dark Lancer | walking to Catacombs 1 |
| 12 | 23:50 | 20 | Catacombs 1 | Dragon Horn the Destroyer (unique) | 3 hostiles, 3 hp |
| 13 | 00:09 | 20 | Catacombs 1 | Dark One | 11 hostiles, mana 2%, belt 0 hp 0 mp |
| 14 | 00:21 | 20 | Catacombs 1 | Bone Weaver | 4 hostiles, mana 20%, 2 hp 0 mp |
| 15 | 00:28 | 20 | Catacombs 1 | Rat Man | 6 hostiles, 3 hp 5 mp |
| 16 | 00:33 | 20 | Catacombs 1 | Star Web the Mad (unique) | 4 hostiles, 1 hp 1 mp |

Counts: Catacombs 1 nine (the card's 9), Stony Field 3, Cave Level 1 2, plus two on the walk to Catacombs 1 (Jail Level 2, Tamoe Highland). Each was followed by a "corpse: reset first / abandoned, resetting" and a fresh game (16 and 16, V). Reading (S): 4 of the 9 Catacombs deaths are named uniques at clvl 17 to 20 with the belt at 0 to 3 healing potions and the mana pool low in 4 cases; none was a loop (one death per about 195 Catacombs minutes) and none needs the door. Deaths per hour never reached the self-pause threshold (0 pauses). The death rate is a cost of the farm, not the reason the farm runs. The owner's death-pause default stays 0; this study does not reopen it.

## 7. Other counters from the card

- 2079 "combat hold" (V): all driver `escape` with reasons "no surround or life above the line:N" 987, "mana:N; no surround ..." 674, "mana:N" 418; it is the combat driver waiting, not a nav loop (U: each is an escape-driver tick; not measured in minutes).
- 604 "invariant no-state-read": see section 4 (U: re-entry stalls).
- 118 kitgate-trip: section 3.
- 6006 "step refused ... not ready" lines are chores steps ("identify (not planned for this visit)" and similar), `hold: true`, harmless (V sample).

## 8. Offline repro with mem.Fake (the question of the brief)

Yes for each cause, no single fixture for the whole run (the 4000-minute run needs the lab).

- The floor arithmetic needs no game: `go run ./cmd/reachcheck` (V, ran here), tests in `internal/reach/reach_test.go` (`TestMainTablesReachDeclaredFloors`, `TestPreFixSorceressTableFails`) and `internal/plandata/sorcvit_test.go`. A "first met clvl 17 against road minLevel 8" assertion for the faithful table is one line there.
- The tapper cap: `cmd/d2scenario/tap_test.go:611` `TestTapperRearmsASpentStopBudget` already drives a `tapper` against an `httptest` board with a Sorceress-shaped and a Paladin-shaped chunk and asserts the 40-stop cap (`:667-681`). A new case that parks the chunk 40 times and then makes the board offer a startable chunk shows "no Start after the cap" in one test. No mem.Fake needed.
- The strike versus hold on the walk refusal: `internal/bot/stallroot_test.go` (`TestBrokeNoPortalRefusalEarns`, a Runner with fakes, the refusal text "area not allowed now: Underground Passage Level 1 (10): route guard (...)" for Sorceress and Paladin) and `internal/bot/boardrefusal_test.go`, `outcome_routeguard_test.go`, `internal/task/gate_hold_test.go` are the nearest fixtures: build the same Runner with max life 97 and the board chunk `sisters_to_the_slaughter/andariel`, run the quest tick three times and assert the chunk is held and not parked. Which side wins today is U (that is what the test would show).
- The savepoint plus fresh game pairing: a Runner with `Cycler` and `Saver` fakes (as `savepoint_test.go`/`farmreset_test.go` do, U: names not opened), `loop.cleared` non-empty, one `savePointStep` then `noTarget`, assert two `NewGame` calls (today) versus one (wanted).
- Not reproducible offline: the lockstep timing of the run, the Catacombs deaths, the door cells (the door code is covered by `internal/nav` tests with the recorded level maps).

## 9. Ranked fix candidates and the lane that owns each

The two owner decisions stay as they are (no Sorceress gate level 18, `slgate-none`; death-pause default 0). None of the candidates below reopens them.

1. **The life-100 floor against the faithful table** (cause 1; 48% of the run). Options, one card: (a) run the Sorceress Andariel arm on the vit-first table (`sorceress_leveling_vitfirst`, already in the catalog and clean in `reachcheck`, row `level.fresh-andariel-sorc-c`); (b) data: lower or relieve the caster `underground_passage` `minMaxLife` 100 for a hero that is within a few points (its `evidence_ref` is "single incident: needs seed set" and it is U whether the 100 is a real floor; the 685 minutes at 97 are a three-point miss); (c) the table itself, which is the faithful SoloLeveling copy (sorcfaith: the owner chose to keep it). Owner: bot lane (`internal/plandata/admission.json`, `internal/plandata/build-*.json`, `internal/reach/known_flags.txt` are all lane bot). (c) and the choice between (a) and (b) are the owner's call, because sorcfaith kept the faithful table on purpose.
2. **The Andariel start is a hold, not three tries**, so a closed road never burns Stops (cause 2, first half). The `to-catacombs` refusal comes from inside the step and parks the chunk (`executor.go:664-667`) although `gate.go:402` and `boardrefusal.go` say it is a hold; the board's readiness for a chunk should also include the walk's closed hop. Owner: bot lane (`internal/task/executor.go`, `internal/task/gate.go`, `internal/bot/questboard.go`, `internal/bot/boardrefusal.go`). Test: the stallroot-style Runner of section 8.
3. **The tapper's hard cap and rearm** (cause 2, second half): once the cap of 40 is reached, an Andariel Start is never tapped again for 3000 minutes. Either count a Stop only when the chunk was parked for a reason other than a transient refusal, or lift the cap when readiness changes (`tapStopHardMax` `tap.go:78`). Owner: lab lane (`cmd/d2scenario/tap.go`); a bug card from the lab lead's own findings, or the tapper change the coordinator files. Note: this alone does not make the hero fight (the road is still closed until minute ~1925), but it makes the run honest: a hero that reaches max life 100 gets asked.
4. **Savepoint then fresh game** (about 215 extra relaunches): after a savepoint relaunch call `forgetGame` (or take the fresh game as the save), so the second Save and Exit disappears. Owner: bot lane (`internal/bot/savepoint.go:164`, `goal.go:242`). Small; the benefit is fewer relaunches and fewer 88-second stalls, not Andariel.
5. **The door code and `gatedoor.go`**: no change warranted by this run. Re-scope lab card sorcdoor1 (TASK-75512, owns `internal/nav/gatedoor.go`): its cause is the road floor and the tapper, not the door; its second criterion ("a fixed pin gets this seed through to an Andariel attempt") needs fixes 1 and 3 above. Owner: coordinator.
6. **Catacombs deaths at clvl 17 to 20** (9 of 16): the belt at 0 to 3 healing potions and the mana pool at 2% to 37% in half of them; a kit minimum for the farm area is the hero lane's (`combat`, `resource` packages) and is a separate study; not needed for the verdict.

## 10. What is not shown (U)

- Whether a Start tap at minute ~1925 would have reached and killed Andariel (the hero was clvl 17 with max life 108, no merc).
- Why the hold branch of the board (`questboard.go:1034-1040`) does not win for the `to-catacombs` refusal (section 3).
- The game-time cost of one relaunch under lockstep (the 3972 minute lines match the 4000 budget, so it looks small).
- Whether 4 of the 248 `newgame` calls come from `playerreset.go:278` (U, 4 unattributed).
- The cause of the 604 no-state-read invariants (U: re-entry windows).
- No earned run was made here; nothing in this doc is verified live beyond what the logs of the 2026-12-22 run show.

## Method notes

- Commands used (all read-only): `zstdcat <log> | grep -E '"msg":"..."'` plus small `python3 -I` counters over the filtered stream; `go run ./cmd/reachcheck`; `git show 1c2f70fda2:cmd/d2scenario/tap.go`. Time axis: the minute lines (one per game minute) and the tapper's `taps_at` (virtual seconds). The first 40 Andariel taps sit at game minutes 290 to 940; wall times in the doc are the run's own clock.
- Files read: `internal/bot/actgate.go`, `farmreset.go`, `savepoint.go`, `relaunch.go`, `observe.go`, `goal.go` (`noTarget`, `syncGames`, `forgetGame`), `task.go` (`freshGameToLevel`), `corpsereset.go`, `earlyroute.go`, `routeguard.go`, `boardrefusal.go`, `questboard.go`, `internal/task/executor.go`, `gate.go`, `internal/nav/gatedoor.go`, `internal/admit/admit.go`, `internal/plandata/admission.json`, `internal/reach/*`, `cmd/d2scenario/tap.go`, `tap_test.go`, `tools/provingground/scenarios/levelfresh.json`, `docs/probes/sorc-b-slow-2026-12-08.md`.
