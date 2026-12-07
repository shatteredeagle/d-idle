# Nav ledger: where level transitions fail, in game minutes (2026-12-07)

> status: current. Card navledger (TASK-9100), step 1 ("measure first") of the owner-approved rebuild in [nav-root-cause-2026-12-07](../research/nav-root-cause-2026-12-07.md) section (d). Tool: `cmd/navledger` (`navledger ledger DIR...`, `navledger walk -in RAW`). Offline only: bot logs and the recorded maps, no game, no bot code changed.
> Tags: V = counted by the tool this run, S = inferred from V, U = not shown. Both tables below are the tool's own output, trimmed to the top rows.

## 1. Method and what the numbers mean

**Ledger (V).** logs read: 858, logs with a nav failure: 262, failure lines: 16778, incidents: 3148 (0 without a game clock), game minutes lost in incidents: 16872 (each stuck episode of a transition charged once, from its first failure to the hero's arrival at the target)

- Input: every `*.bot.log` under `~/.cache` on the dev box (876 files, 858 after dropping name+size duplicates; the review counted 858 logs and 16443 lines, this run 16778 lines because newer logs exist). One log is one run.
- A nav failure is an `"action failed"` line whose `err` starts `exit to X: nav: ...` or `no route from A (a) to B (b)`, plus nav's own line `stalled in a pocket, escaping by town portal`. `exit to X: combat: left the game to survive` is NOT nav and is dropped. The bot wraps the nav error with `%v` (`internal/bot/goal.go:1454`) and logs `"cause":"other"` for it; the ledger parses the text instead (`no route`, `no exit to that level` with and without `(nothing new since the last search)`, `walking out to level N did not change the level`, `cause=door_far_side`, `blocked_by_objects`, `exit_trigger` or `trigger area of an unwanted exit`, `cut_off`, `already there: empty path`, `left level N for M but ended in K`, `escaped from level N`). The bot is not touched.
- From-level: the id in `level N from M` or `no route from ... (a)`, else the level of the last `arrival` or `minute` line. To-level: the id in the error, else the name in `exit to NAME` mapped through `internal/plandata/areas.json`. Approach side: the `from` of the arrival that put the hero on the from-level (the column "usual approach from"). The log has no static transition kind, so "kind" is the obstacle the error text shows, not a property of the gate.
- Incident: consecutive failures with the same (from, to, error class) in one log collapse to one.
- Game minutes: the `minute` lines carry the game clock (`age`) and game time runs about 3.5 times faster than wall time in the lockstep lab (one log: 204 game minutes in 59 wall minutes), so wall time is converted by interpolating them. Lost minutes: repeated incidents of one (from, to) in one log form a stuck EPISODE until the hero arrives at `to` or stays away for 30 game minutes. The episode is charged ONCE, to its first incident, from its first failure to the hero's arrival at `to` (when that is within 30 minutes of the last failure) else to the end of the last incident. So the sum never counts a minute twice, a lower bound because the minutes before the first logged failure are not counted. Consequence: in the by-class and by-kind tables an episode sits in its FIRST incident's class; read the by-transition table for the pair total. "never reached": incidents after which the hero never arrived at `to` in that log.
- U: the logs span many tips; fixes landed during the window, so a row is "what happened in the logs", not "what main does now". The column "last seen" shows which rows are still alive (12-07 is the newest log). The ledger cannot split by tip.

## 2. Ledger result (V)

### By transition and error class, ranked by game minutes lost

| # | from | to | kind | error class | incidents | logs | lines | game min lost | median | p90 | span min | never reached | usual approach from | last seen |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | Monastery Gate | Outer Cloister | exit (walk/door/stairs) | no_exit_seen | 1460 | 25 | 11578 | 9969 | 0.0 | 0.0 | 3076 | 1415 | Tamoe Highland | 12-07 |
| 2 | Cathedral | Inner Cloister | door (far side) | door_far_side | 168 | 48 | 1370 | 1891 | 13.1 | 19.4 | 370 | 30 | Catacombs 1 | 12-07 |
| 3 | Burial Grounds | Crypt | exit (walk/door/stairs) | no_exit_seen | 101 | 4 | 399 | 993 | 0.0 | 60.7 | 125 | 101 | Cold Plains | 12-06 |
| 4 | Stony Field | (town portal) | town portal escape | pocket_escape | 36 | 25 | 36 | 564 | 0.0 | 0.6 | 564 | 0 | Rogue Encampment | 12-07 |
| 5 | Monastery Gate | Outer Cloister | walk border | walk_out_no_change | 117 | 29 | 514 | 563 | 0.0 | 11.1 | 304 | 86 | Tamoe Highland | 12-07 |
| 6 | Tower Cellar 2 | Tower Cellar 1 | walk, unwanted-exit trigger | exit_trigger | 45 | 1 | 363 | 480 | 3.4 | 28.2 | 8 | 10 | Tower Cellar 3 | 12-07 |
| 7 | Outer Cloister | Barracks | exit (walk/door/stairs) | no_exit_seen | 63 | 5 | 63 | 317 | 0.4 | 19.3 | 19 | 53 | Monastery Gate | 12-07 |
| 8 | Lut Gholein | Duriel's Lair | town to field (waypoint/portal) | no_route | 12 | 3 | 140 | 212 | 0.0 | 58.7 | 90 | 12 | Lost City | 12-04 |
| 9 | Burial Grounds | Mausoleum | exit (walk/door/stairs) | no_exit_seen | 32 | 2 | 123 | 206 | 0.0 | 26.6 | 42 | 25 | Cold Plains | 12-06 |
| 10 | Outer Cloister | Barracks | walk border | walk_out_no_change | 28 | 3 | 118 | 169 | 0.0 | 0.0 | 99 | 28 | Rogue Encampment | 12-07 |
| 11 | Catacombs 2 | Catacombs 3 | walk, unwanted-exit trigger | exit_trigger | 23 | 3 | 91 | 141 | 0.7 | 24.2 | 12 | 10 | Catacombs 1 | 12-06 |
| 12 | Catacombs 2 | Catacombs 3 | walk, cut off | cut_off | 20 | 6 | 48 | 114 | 0.9 | 16.5 | 15 | 7 | Catacombs 1 | 12-07 |
| 13 | Monastery Gate | Outer Cloister | walk, ended elsewhere | ended_elsewhere | 27 | 12 | 27 | 101 | 0.0 | 7.6 | 3 | 20 | Monastery Gate | 12-07 |
| 14 | Tower Cellar 2 | Tower Cellar 3 | walk, ended elsewhere | ended_elsewhere | 4 | 1 | 4 | 69 | 21.0 | 21.4 | 1 | 0 | Tower Cellar 2 | 12-07 |
| 15 | Tristram | Tamoe Highland | portal (Tristram) | no_route | 13 | 7 | 69 | 65 | 5.4 | 10.1 | 1 | 1 | Stony Field | 12-07 |
| 16 | Tower Cellar 3 | Tower Cellar 4 | exit (walk/door/stairs) | no_path_other | 2 | 1 | 2 | 59 | 29.8 | 29.8 | 1 | 0 | Tower Cellar 2 | 12-07 |
| 17 | Lut Gholein | Tal Rasha Tomb 1 | town to field (waypoint/portal) | no_route | 7 | 5 | 67 | 51 | 1.3 | 15.8 | 42 | 7 | Lost City | 12-04 |
| 18 | Tristram | Black Marsh | portal (Tristram) | no_route | 8 | 7 | 39 | 48 | 3.0 | 8.4 | 0 | 0 | Stony Field | 12-07 |
| 19 | Barracks | Jail 1 | walk, ended elsewhere | ended_elsewhere | 3 | 2 | 3 | 44 | 11.2 | 21.5 | 0 | 0 | Outer Cloister | 12-07 |
| 20 | Catacombs 3 | Catacombs 4 | walk, unwanted-exit trigger | exit_trigger | 9 | 3 | 14 | 43 | 0.2 | 16.2 | 3 | 7 | Catacombs 2 | 12-06 |
| 21 | Catacombs 2 | Catacombs 3 | walk, ended elsewhere | ended_elsewhere | 15 | 9 | 15 | 41 | 0.8 | 3.8 | 2 | 9 | Catacombs 1 | 12-07 |
| 22 | Cathedral | Inner Cloister | exit (walk/door/stairs) | no_exit_seen | 6 | 5 | 6 | 41 | 12.1 | 13.5 | 2 | 3 | Catacombs 1 | 12-07 |

### By transition (all error classes)

| # | from | to | incidents | logs | game min lost | classes |
|---|---|---|---|---|---|---|
| 1 | Monastery Gate | Outer Cloister | 1605 | 56 | 10634 | cut_off 1, ended_elsewhere 27, no_exit_seen 1460, walk_out_no_change 117 |
| 2 | Cathedral | Inner Cloister | 182 | 52 | 1957 | door_far_side 168, no_exit_nothing_new 5, no_exit_seen 6, other 3 |
| 3 | Burial Grounds | Crypt | 101 | 4 | 993 | no_exit_seen 101 |
| 4 | Stony Field | (town portal) | 36 | 25 | 564 | pocket_escape 36 |
| 5 | Outer Cloister | Barracks | 156 | 12 | 514 | ended_elsewhere 4, no_exit_nothing_new 61, no_exit_seen 63, walk_out_no_change 28 |
| 6 | Tower Cellar 2 | Tower Cellar 1 | 218 | 10 | 487 | already_there 172, exit_trigger 45, pocket_escape 1 |
| 7 | Catacombs 2 | Catacombs 3 | 65 | 20 | 309 | cut_off 20, ended_elsewhere 15, exit_trigger 23, no_exit_seen 3, other 2, pocket_escape 2 |
| 8 | Lut Gholein | Duriel's Lair | 12 | 3 | 212 | no_route 12 |
| 9 | Burial Grounds | Mausoleum | 32 | 2 | 206 | no_exit_seen 32 |
| 10 | Tower Cellar 2 | Tower Cellar 3 | 15 | 5 | 99 | blocked_by_objects 4, ended_elsewhere 4, no_exit_seen 1, pocket_escape 3, walk_out_no_change 3 |
| 11 | Tower Cellar 3 | Tower Cellar 4 | 6 | 2 | 91 | blocked_by_objects 1, ended_elsewhere 2, no_path_other 2, walk_out_no_change 1 |
| 12 | Tristram | Tamoe Highland | 13 | 7 | 65 | no_route 13 |
| 13 | Catacombs 3 | Catacombs 4 | 20 | 10 | 57 | cut_off 6, ended_elsewhere 4, exit_trigger 9, pocket_escape 1 |
| 14 | Barracks | Jail 1 | 10 | 4 | 51 | cut_off 7, ended_elsewhere 3 |
| 15 | Lut Gholein | Tal Rasha Tomb 1 | 7 | 5 | 51 | no_route 7 |
| 16 | Tristram | Black Marsh | 8 | 7 | 48 | no_route 8 |

### By error class

| key | incidents | logs | game min lost | median | never reached |
|---|---|---|---|---|---|
| no_exit_seen | 1675 | 38 | 11566 | 0.0 | 1600 |
| door_far_side | 175 | 48 | 1900 | 12.2 | 36 |
| walk_out_no_change | 150 | 36 | 779 | 0.0 | 116 |
| exit_trigger | 97 | 11 | 763 | 2.8 | 34 |
| pocket_escape | 441 | 129 | 611 | 0.0 | 0 |
| no_route | 129 | 38 | 514 | 0.3 | 78 |
| ended_elsewhere | 97 | 39 | 405 | 1.1 | 44 |
| cut_off | 37 | 13 | 136 | 0.9 | 11 |
| no_path_other | 9 | 7 | 85 | 0.7 | 0 |
| blocked_by_objects | 14 | 8 | 63 | 0.0 | 10 |
| other | 16 | 14 | 41 | 1.0 | 3 |
| already_there | 242 | 21 | 9 | 0.0 | 1 |
| no_exit_nothing_new | 66 | 7 | 0 | 0.0 | 66 |

### By kind

| key | incidents | logs | game min lost | median | never reached |
|---|---|---|---|---|---|
| exit (walk/door/stairs) | 1757 | 46 | 11654 | 0.0 | 1665 |
| door (far side) | 175 | 48 | 1900 | 12.2 | 36 |
| walk border | 150 | 36 | 779 | 0.0 | 116 |
| walk, unwanted-exit trigger | 97 | 11 | 763 | 2.8 | 34 |
| town portal escape | 441 | 129 | 611 | 0.0 | 0 |
| walk, ended elsewhere | 97 | 39 | 405 | 1.1 | 44 |
| town to field (waypoint/portal) | 19 | 6 | 263 | 0.0 | 19 |
| portal (Tristram) | 91 | 28 | 205 | 0.2 | 41 |
| walk, cut off | 37 | 13 | 136 | 0.9 | 11 |
| barrels/objects | 14 | 8 | 63 | 0.0 | 10 |
| route (portal/waypoint-only) | 18 | 8 | 45 | 0.7 | 17 |
| town edge | 9 | 7 | 38 | 3.0 | 4 |
| walk, empty path | 242 | 21 | 9 | 0.0 | 1 |
| boat/act change | 1 | 1 | 1 | 1.0 | 1 |

### By act of the from level

| key | incidents | logs | game min lost | median | never reached |
|---|---|---|---|---|---|
| act 1 | 3094 | 215 | 16559 | 0.0 | 1961 |
| act 2 | 41 | 9 | 307 | 0.1 | 34 |
| act 4 | 5 | 3 | 5 | 0.7 | 0 |
| act 3 | 2 | 2 | 1 | 1.0 | 1 |
| act 5 | 6 | 5 | 1 | 0.1 | 3 |

Act 1 holds 98 % of the minutes. That is where the bot has played: acts 2 to 5 appear only through the drill and Tristram/Duriel route failures (U: no evidence about Acts 2 to 5 transitions from play, only from the maps in section 3).

## 3. Offline walk rate (V, with the limits below)

seeds: 31, level visits used: 3317 (skipped, no grid or error: 0), exits+borders seen: 6298, borders with no open cell (far-side closed, excluded from pairs): 267, pair rows whose entry could not be placed on open ground: 104

Method: `navledger walk` reads the `navinfer collect` raw dumps (31 of the 64 seed dirs on the worker host have `truth.json` and all their grids; 3317 level visits). Per level the entry points are the hero's arrival cell and every exit or open border; the exits are the bot's tile exits and the middle of the longest open run of each linked true edge (a border closed along its whole length, 267 of them, is the far-side-door class and is left out of the pairs). Every (entry, exit) pair of a level is checked on three grids: the arrival grid, the grid after `debug rooms up`, and the rooms-up grid with the 5x5 cells around every door preset opened. Walkable = same 8-connected component (no corner cutting), the nearest open cell within 12 (entry) and 25 (tile exit) or 6 (border) subtiles. The share is of directed (entry, exit) pairs, so it is not the "2572 level pairs" of the earlier measurement (that counted edges, this counts entries times exits per level).

| transition class | act | entry-exit pairs | walkable at arrival | walkable after rooms up | share up | walkable with doors opened | of pairs, an end not on open ground |
|---|---|---|---|---|---|---|---|
| tile-exit level, to tile exit | act 1 | 2024 | 1357 | 1244 | 61.5% | 1798 | 0 |
| tile-exit level, to tile exit | act 2 | 3720 | 2105 | 1925 | 51.7% | 2799 | 0 |
| tile-exit level, to tile exit | act 3 | 1440 | 1345 | 1345 | 93.4% | 1345 | 0 |
| tile-exit level, to tile exit | act 5 | 1440 | 1364 | 1364 | 94.7% | 1364 | 0 |
| town, to open border | act 1 | 31 | 31 | 31 | 100.0% | 31 | 0 |
| town, to open border | act 2 | 96 | 96 | 96 | 100.0% | 96 | 0 |
| town, to open border | act 3 | 17 | 17 | 17 | 100.0% | 17 | 0 |
| town, to open border | act 5 | 23 | 23 | 0 | 0.0% | 0 | 0 |
| town, to tile exit | act 2 | 306 | 306 | 306 | 100.0% | 306 | 0 |
| walk-link level, to open border | act 1 | 1100 | 1020 | 1017 | 92.5% | 1032 | 25 |
| walk-link level, to open border | act 2 | 570 | 566 | 566 | 99.3% | 566 | 4 |
| walk-link level, to open border | act 3 | 1384 | 1129 | 1129 | 81.6% | 1129 | 33 |
| walk-link level, to open border | act 4 | 236 | 146 | 146 | 61.9% | 146 | 0 |
| walk-link level, to open border | act 5 | 174 | 158 | 158 | 90.8% | 158 | 16 |
| walk-link level, to tile exit | act 1 | 872 | 812 | 802 | 92.0% | 854 | 9 |
| walk-link level, to tile exit | act 2 | 440 | 412 | 400 | 90.9% | 439 | 0 |
| walk-link level, to tile exit | act 3 | 1951 | 1310 | 1310 | 67.1% | 1310 | 17 |
| walk-link level, to tile exit | act 4 | 131 | 57 | 57 | 43.5% | 57 | 0 |
| walk-link level, to tile exit | act 5 | 72 | 72 | 72 | 100.0% | 72 | 0 |
| TOTAL | | 16027 | 12326 | 11985 | 74.8% | 13519 | 104 |

Limits (U): this is a flood fill over the engine's open grid, not `internal/nav`'s A*; the door stamp is the same 5x5 rule the measurement used, not the real door state; the entry is the arrival cell of `debug goto`, which is not always where a hero from the neighbour lands (Den of Evil: the arrival cell is on rock and snaps to another component); an exit that is far inside the wall snaps to the nearest open ground, which may be a different pocket than the real approach. Read the shares as "which classes have unwalkable pairs at all", not as probabilities.

### Unwalkable after rooms up, by level (306 distinct rows; the full list is `navledger walk -in RAW -top 400`)

| level | name | unwalkable rows | share of seeds unwalkable | rows that opening doors fixes |
|---|---|---|---|---|
| 51 | Harem 2 (A2) | 16 | 100% | 16 |
| 52, 53 | Palace Cellar 1, 2 (A2) | 16 each | 91% | 4 |
| 80, 81, 82 | Kurast Bazaar, Upper Kurast, Causeway (A3) | 11, 11, 9 | 100% | 0 |
| 50 | Harem 1 (A2) | 5 | 100% | 0 |
| 29, 30, 31 | Jail 1, 2, 3 (A1) | 4 each | 94 to 97% | 4 |
| 34, 35, 36 | Catacombs 1, 2, 3 (A1) | 4 each | 74 to 97% | 3 to 4 |
| 28, 32, 37 | Barracks, Inner Cloister, Catacombs 4 (A1) | 1 to 4 | 100% | all |
| 26 | Monastery Gate to Outer Cloister border (A1) | 1 | 100% (26 of 26 seeds) | 0 |
| 107 | River of Flame (A4) | 7 | 82% | 0 |
| 76, 78 | Spider Forest, Flayer Jungle (A3) | 18, 16 | 59%, 24% | 0 |
| 3 | Cold Plains (A1) | 15 | 9% | 0 |
| 56, 57, 58 | Halls of the Dead 1, 2, Claw Viper Temple 1 (A2) | 4 each | 66 to 92% | 4 |

What the table says (S): in Act 1 the rows that stay unwalkable are DOORS: Jail 1 to 3, Catacombs 1 to 4, Barracks, Inner Cloister (open the doors and 100 % connect), all seeds. In Acts 2 to 5 most unwalkable rows are NOT fixed by door presets: Harem and Palace Cellar (A2, Harem 2 yes, Palace no), the three Kurast levels (A3: 100 % of seeds, U: the cause is not shown; a bridge, water or a gate object the door stamp does not know are the candidates), River of Flame (A4), Spider Forest and Flayer Jungle (A3). Those are the levels where "walk from the entry to the exit" needs a bridge, a gate or an object state the planner has no edge for, and no run has played them. At arrival 12326 of 16027 pairs are walkable, after rooms up 11985, with doors opened 13519 (84 %).

## 4. Conclusion: which classes cost the most minutes

Top 5 transition classes by game minutes lost (V, pair totals from the by-transition table, 16872 minutes in 3148 incidents in total):

| # | transition | minutes | incidents | logs | what it is |
|---|---|---|---|---|---|
| 1 | Monastery Gate to Outer Cloister (26 to 27) | 10634 (63 %) | 1605 | 56 | the gate door: no exit seen 1460, walked out no change 117, ended elsewhere 27; ALIVE in the 12-07 runs. Review classes 1 and 2. |
| 2 | Cathedral to Inner Cloister (33 to 32) | 1957 | 182 | 52 | the far-side door (`door_far_side` 168): a typed cause already, still the second biggest, 13 game minutes per incident. Review class 1. |
| 3 | Burial Grounds to Crypt and Mausoleum (17 to 18, 19) | 993 + 206 = 1199 | 133 | 4 and 2 | `no exit to that level` and `blocked_by_objects`, Act 1 early. NOT in the review. |
| 4 | Pocket escape by town portal (any field level; Stony Field 564, Cold Plains 17) | 611 | 441 | 129 | the escape works but reports a failed exit (`ended_elsewhere` adds 405 more). Review class 4; spread over many levels, so cheap per incident, most frequent. |
| 5 | Outer Cloister to Barracks (27 to 28) | 514 | 156 | 12 | the same Cloister gate family as 1, 4 sub-classes. Review class 1 and 2. |

Next in line: Tower Cellar 2 to 1 (487 minutes, 218 incidents but ONE log: `already_there` 172 and `exit_trigger` 45, class 3 and 4), Catacombs 2 to 3 (309, three mixed classes), Lut Gholein to Duriel's Lair (212, route layer, Act 2 quest drill), Tristram as a source (route layer, 91 incidents, 205 minutes over 28 logs: frequent, cheap).

By review class (S, from the by-class and by-kind tables): doors and gate state (classes 1 and 2 at the Monastery, Cathedral, Cloister) are about 78 % of all minutes (the three gates of the next paragraph, 13105 of 16872); the mouth gate (exit_trigger) 763 minutes; the route layer (`no_route`) only 514 minutes over 129 incidents, so Tristram and Lut Gholein are frequent but cheap; pocket escapes and `ended_elsewhere` together 1016.

**What this means for the order of steps 2 to 5 (S):**
1. The transition executor with ONE gate/door handler (review T3, doors as planner edges) pays most by a wide margin: it is two or three levels (Monastery Gate, Cathedral, Outer Cloister and Barracks) worth about 13000 of 16872 minutes. Do it first, on those three gates, with the approach side as a parameter (the ledger's "usual approach from" shows the gate is attacked from Tamoe Highland and the town portal).
2. Replan from anywhere (T2) ranks next on count (441 pocket escapes plus 97 `ended_elsewhere`) but only about 1000 minutes; it also fixes the route layer (514). Worth it for the typed result, not for the minutes.
3. The transition table (T1) removes the route layer (514 minutes) and is the only step that reaches Acts 2 to 5 data; build it with the unwalkable list of section 3 as its test.
4. The offline corpus (T4) should start with the unwalkable rows: Act 1 doors (known), Harem/Palace Cellar, Kurast, River of Flame, Spider Forest and Flayer Jungle, which no log has played. T5 (live smoke) is the only way to learn their minutes.

**Missed by the review (V):**
- Burial Grounds to Crypt and Mausoleum (1199 minutes, 6 logs): `no exit to that level` while the exit is on the map and `blocked_by_objects` at the Mausoleum; same shape as the Monastery gate, different level, Act 1 early game.
- Tower Cellar 2 to 1 `already there: empty path` 172 and `exit_trigger` 45 in one log: an arrival bounce class (review class 3) at the tower stairs, one run produced 218 incidents.
- 36 pocket escapes start in Stony Field and 20 in Cold Plains: the escape fires on open-field levels, not only in dungeons.
- Acts 2 to 5: unwalkable by flood fill in Kurast, Harem, Palace Cellar, River of Flame with no door explanation (section 3). The review's class 1 "YES, S, no sweep" for Acts 2 to 5 is now a list.

## 5. Reproduce

```
go build -o /tmp/navledger ./cmd/navledger
/tmp/navledger ledger -top 40 ~/.cache          # about 4 to 10 minutes for 8 GB of logs
/tmp/navledger walk -in <navinfer raw dir> -top 400
```
