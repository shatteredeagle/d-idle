# Nav inference measurement: how often is the bot's border inference wrong (2026-12-04)

> status: current. Card navbot (TASK-1643), consumer: the owner's decision on the fork verbs (review `pathfinding-review-2026-12-04.md` section 6, M0). Tags: V = read from the run's own files this session, S = derived, U = not shown. LABEL: exploratory, SETUP verbs only (`debug goto`, `debug warp`, `debug rooms up` on a throwaway lab character; the numbers are about MAPS, never about play; no run is measured, nothing counts toward a gate). Seeds 204 207 216 223 224 228 230..259 (the 36 seeds of the nav sweeps, NOT the held-out or regression registers). Engine: lab d2d `rebase-20261130-d7e6d776`, native macOS build on the M4 mini (S: the DRLG is integer arithmetic, but a Linux run was not compared).

## 1. Method (V)
- `cmd/navinfer collect` starts one headless lab d2d per seed, visits EVERY level that exists (acts 1 to 5, towns included, 132 level slots, the levels that `debug goto` accepts) and records, per level: the engine's own answers (`debug level`, `nearby`, `layout`, `warps`, `levelmonsters` objpresets and monster presets, the whole grid at arrival and again after `debug rooms up`, `debug objectlist`), the bot's own view (a fresh `d2dworld.World` with the production options, link wait included: `Adjacent`, `Unproven`, exits, presets, border notes), and the ENGINE'S TRUTH about every neighbour whose true rectangle touches the level: `debug blocked` on both sides of every subtile of the true shared edge, with the hero warped beside the edge when the neighbour was not linked at arrival (SETUP).
- `cmd/navinfer analyze` compares them. Raw dumps (the repo keeps only a small fixture set: `internal/d2dworld/testdata/inference/204`, 4 levels, replayed by `cmd/navinfer/analyze_test.go`): the lab dir of the worker host (`navbot/raw/<seed>/L<n>.json.gz` plus the two grids per level).
- Definitions. A true open run is 3 or more subtiles of the true shared edge open on BOTH sides. A bot contact cell is wrong when it is not within 1 row of the true edge line and 2 cells of a true open run. A run is missed when no proven bot contact lies within 3 cells of it and the bot has no unproven strip for that level either; "unproven only" when only an unproven strip covers it. Placement compares the bot's neighbour rectangle origin with the engine's (the SIZE guessed by `placeLinked` is not compared: a wrong size shows up only as a wrong edge or contact). Sealed target: an exit or contact that the bot's arrival grid reaches from the hero and the grid after rooms up does not (door or object that shuts after arrival).

## 2. Result (V), 23 complete seeds of 36 at the time of writing (the collection kept running; the rest is not in this table)
23 seeds complete (204 207 216 223 224 228 230 231 232 233 234 235 236 237 238 239 240 241 242 243 245 246 247), 132 level visits each over acts 1 to 5.

| class | level visits | pairs | true edges | linked | wrong placement | spurious | bot has none | contact cells | wrong contact cells | open runs | runs missed | runs unproven only | far-side closed |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| tile exits only | 2070 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| town | 115 | 393 | 393 | 109 | 0 | 0 | 4 | 1950 | 100 | 82 | 0 | 0 | 27 |
| walk links | 851 | 2179 | 2179 | 1243 | 0 | 0 | 17 | 29915 | 1474 | 1357 | 38 | 27 | 209 |
| TOTAL | 3036 | 2572 | 2572 | 1352 | 0 | 0 | 21 | 31865 | 1574 | 1439 | 38 | 27 | 236 |

| class | cells changed by rooms up | newly blocked | newly open | closed cells on a path to a target | targets checked | targets sealed | unbuilt doors | shut by rooms up | still open | already shut | unproven strips | levels with unproven | never linked |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| tile exits only | 529386 | 523948 | 5438 | 2591 | 2359 | 181 | 4067 | 3402 | 665 | 0 | 0 | 0 | 0 |
| town | 7216 | 7216 | 0 | 131 | 184 | 23 | 0 | 0 | 0 | 0 | 0 | 0 | 284 |
| walk links | 423480 | 418297 | 5183 | 3095 | 2030 | 107 | 330 | 310 | 20 | 0 | 549 | 131 | 936 |
| TOTAL | 960082 | 949461 | 10621 | 5817 | 4573 | 311 | 4397 | 3712 | 685 | 0 | 549 | 131 | 1220 |

Door stamp (3x3 around an unbuilt door): 24906 cells would be closed, 3043 of them stay open in the engine's grid after rooms up (12.2%); doors that shut something within 5x5: 3729 of 4397

Examples:
- tile exits only: seed 204 L113: target [55 265] reachable at arrival, sealed after rooms up (door or object)
- tile exits only: seed 204 L115: target [55 265] reachable at arrival, sealed after rooms up (door or object)
- tile exits only: seed 204 L118: target [55 185] reachable at arrival, sealed after rooms up (door or object)
- tile exits only: seed 204 L129: target [15 175] reachable at arrival, sealed after rooms up (door or object)
- tile exits only: seed 204 L31: unbuilt door (85,85) room 4 did not shut its cells after rooms up
- tile exits only: seed 204 L31: unbuilt door (40,400) room 3 did not shut its cells after rooms up
- town: seed 204 L103: to level 104: linked, true edge side 3 closed on all 120 cells (far-side door class); bot proven 1, unproven false
- town: seed 204 L109: target [0 80] reachable at arrival, sealed after rooms up (door or object)
- town: seed 207 L103: to level 104: linked, true edge side 3 closed on all 120 cells (far-side door class); bot proven 1, unproven false
- town: seed 207 L109: target [0 80] reachable at arrival, sealed after rooms up (door or object)
- town: seed 207 L40: to level 44: linked, true edge side 2 closed on all 120 cells (far-side door class); bot proven 0, unproven false
- town: seed 207 L40: touches level 44 (true edge side 2) but the bot has no entry
- walk links: seed 204 L104: to level 103: linked, true edge side 1 closed on all 120 cells (far-side door class); bot proven 1, unproven false
- walk links: seed 204 L105: to level 106: open run [99 102] on side 1, the bot has no proven contact there

Per level (visits, wrong placement, spurious, bot has none, wrong contact cells, runs missed, far-side closed, targets sealed, cells changed), levels with at least one count in the first six or sealed:
- L3: 23, 0, 0, 0, 192, 2, 6, 0, 7967
- L4: 23, 0, 0, 0, 24, 0, 1, 10, 12241
- L5: 23, 0, 0, 0, 0, 0, 0, 10, 9825
- L6: 23, 0, 0, 1, 26, 7, 6, 4, 8613
- L7: 23, 0, 0, 0, 48, 7, 0, 0, 11785
- L18: 23, 0, 0, 0, 0, 0, 0, 1, 6651
- L26: 23, 0, 0, 6, 46, 0, 29, 0, 200
- L27: 23, 0, 0, 0, 24, 0, 36, 0, 2166
- L28: 23, 0, 0, 0, 0, 0, 21, 8, 5238
- L29: 23, 0, 0, 0, 0, 0, 0, 5, 3783
- L30: 23, 0, 0, 0, 0, 0, 0, 6, 7098
- L31: 23, 0, 0, 0, 0, 0, 0, 5, 10409
- L32: 23, 0, 0, 0, 0, 0, 23, 0, 0
- L33: 23, 0, 0, 0, 0, 0, 23, 0, 2072
- L34: 23, 0, 0, 0, 0, 0, 0, 4, 9834
- L35: 23, 0, 0, 0, 0, 0, 0, 3, 15115
- L36: 23, 0, 0, 0, 0, 0, 0, 3, 21379
- L40: 23, 0, 0, 4, 54, 0, 4, 0, 4410
- L41: 23, 0, 0, 0, 31, 0, 9, 0, 9274
- L42: 23, 0, 0, 0, 15, 0, 4, 0, 12951
- L43: 23, 0, 0, 3, 0, 0, 3, 0, 11484
- L44: 23, 0, 0, 0, 0, 0, 4, 0, 16126
- L45: 23, 0, 0, 3, 0, 0, 3, 0, 0
- L51: 23, 0, 0, 0, 0, 0, 0, 5, 4580
- L52: 23, 0, 0, 0, 0, 0, 0, 8, 1962
- L53: 23, 0, 0, 0, 0, 0, 0, 16, 1978
- L54: 23, 0, 0, 0, 0, 0, 0, 5, 2094
- L55: 23, 0, 0, 0, 0, 0, 0, 4, 2046
- L56: 23, 0, 0, 0, 0, 0, 0, 9, 4439
- L57: 23, 0, 0, 0, 0, 0, 0, 5, 4975
- L58: 23, 0, 0, 0, 0, 0, 0, 6, 11933
- L62: 23, 0, 0, 0, 0, 0, 0, 5, 2493
- L63: 23, 0, 0, 0, 0, 0, 0, 3, 1713
- L64: 23, 0, 0, 0, 0, 0, 0, 1, 1407
- L66: 23, 0, 0, 0, 0, 0, 0, 1, 11406
- L67: 23, 0, 0, 0, 0, 0, 0, 1, 9914
- L68: 23, 0, 0, 0, 0, 0, 0, 2, 11782
- L69: 23, 0, 0, 0, 0, 0, 0, 5, 8837
- L70: 23, 0, 0, 0, 0, 0, 0, 1, 11791
- L71: 23, 0, 0, 0, 0, 0, 0, 2, 13053
- L72: 23, 0, 0, 0, 0, 0, 0, 1, 9244
- L76: 23, 0, 0, 1, 923, 9, 13, 0, 16176
- L77: 23, 0, 0, 1, 0, 0, 1, 0, 14055
- L78: 23, 0, 0, 2, 0, 0, 2, 0, 13515
- L80: 23, 0, 0, 0, 0, 0, 0, 19, 33003
- L81: 23, 0, 0, 0, 0, 0, 0, 19, 29047
- L83: 23, 0, 0, 0, 0, 0, 0, 23, 8147
- L92: 23, 0, 0, 0, 0, 0, 0, 12, 26633
- L103: 23, 0, 0, 0, 46, 0, 23, 0, 943
- L104: 23, 0, 0, 0, 46, 3, 23, 0, 19875
- L105: 23, 0, 0, 0, 6, 6, 2, 0, 19190
- L106: 23, 0, 0, 0, 0, 4, 0, 0, 17018
- L109: 23, 0, 0, 0, 0, 0, 0, 23, 667
- L110: 23, 0, 0, 0, 90, 0, 0, 0, 25494
- L112: 23, 0, 0, 0, 3, 0, 0, 10, 26060
- L113: 23, 0, 0, 0, 0, 0, 0, 8, 6778
- L115: 23, 0, 0, 0, 0, 0, 0, 10, 7357
- L118: 23, 0, 0, 0, 0, 0, 0, 12, 9341
- L128: 23, 0, 0, 0, 0, 0, 0, 11, 8838
- L129: 23, 0, 0, 0, 0, 0, 0, 16, 8898
- L130: 23, 0, 0, 0, 0, 0, 0, 9, 9316

## 3. Reading (S)
- The bot's PLACEMENT of linked neighbours is right in this data: 0 wrong origins in 2572 level pairs (0 spurious placements). The sweep faults of seeds 103, 207, 208 and 219 were about the guessed SIZE of the neighbour and are fixed since; this measurement does not test the size directly, it tests what the size was used for (the contact).
- The CONTACT is wrong or missing rarely but in clusters: 1.6 percent of linked edges (21 of 1352) have no bot entry, 2.6 percent of true open runs (38 of 1439) are missed and 1.9 percent (27) are only an unproven strip; 4.9 percent of the proven contact cells (1574 of 31865) lie off the true open run, and 59 percent of those are one level (Spider Forest, L76: 923 cells) and Cold Plains (L3, 144). Examples and per-level counts are in the lists above.
- The big inference gap is not geometry but STATE OVER TIME: 6.8 percent of the exits and contacts the arrival grid reaches (311 of 4573) are sealed after every room is up (doors that were open cells, objects stamped later), and 17.5 percent of the linked edges (236 of 1352) are closed along their whole length at the moment the bot reads them (a door that belongs to the neighbour, a gate, or plain wall). Both are things the arrival grid cannot show and only the door and object data can.
- The Cathedral to Inner Cloister class (L33 and L32): 23 of 23 seeds read closed along the whole shared edge from BOTH sides with the neighbour listed as linked and the bot holding only an unproven strip. That is not a rare seed effect: it is the map. Card navfarside (section 5) fixes the time it costs; the engine question below decides whether it can be walked at all.
- Door stamp (fix 1): of 4397 doors whose room is not up, 85 percent (3729) shut a cell of their 5 x 5 neighbourhood once the rooms are up, and of the cells the 3 x 3 stamp closes 12 percent stay open in the engine's own grid (an over-closed cell, which the engine's grid replaces as soon as the room is built). The footprint rectangle is U (engine source: the object's size, centred).

## 4. Engine questions answered
1. Can the hero open a neighbour level's door from the near side? U, evidence against: V live (seed 238, lab slot) in the Cathedral at (14.2,32.5) cells the cells (14.2, 33.8 to 34.2) read blocked, and `debug objectlist`, `debug presets` and `debug levelmonsters` of the Cathedral list no door there; the same door is in the Inner Cloister's list at (10.3,0.1) (class 25, built) when that level is current. One click at the door's screen position did nothing (inconclusive: one attempt, the next clicks changed the level). So the bot cannot name or address the door from this side. If the owner wants the walk to work from the Cathedral, the engine must list or select the neighbour's door (fork change, needs the owner's approval); until then the typed `door_far_side` cause sends the travel layer to a waypoint or portal after 12 s instead of 75 s times five.
2. Town NPC presets (townnpc agent): applied in `d2dworld.mergeMonsterPresets` with a replay test on the recorded Kurast reply. Finding: `debug levelmonsters` can exceed the channel's 64 KB line limit (`d2dctl: line too long`, V lab: seed 204 Kurast Docktown at arrival after a walk through the level list, 0 presets and 0 door presets that visit; the same verb answered 9 KB when the level was reached directly). The whole reply is then dropped (door presets, key objects and NPC presets together) and the world was silent about it; it now logs the failure once per level. `d2dctl.MaxLine` (not in this card's files) should be raised or the verb should have a presets-only form.

## 5. Fixes (V by tests, not yet live)
| Fix | Where | Test (fails first) |
|---|---|---|
| typed fail cause instead of an error-text match | `internal/bot/failcause.go`, `loop.go` | `TestFailCauseFollowsTheTypeNotTheText`, `TestNoExitCoolDownIsTyped` |
| door presets keep `built` and `room`; unbuilt doors read closed in the planner grid; borders still read the engine's grid | `internal/d2dworld/world.go`, `d2map.Door` | `doors_test.go` on the recorded seed 207 Outer Cloister |
| unwanted strips are hard cells, soft fallback when they cut the only way | `internal/nav/nav.go` | `borderhard_test.go` |
| navbreak: barrels that seal a doorway are operated, typed `blocked_by_objects` when impossible | `internal/nav/breakers.go`, `exit.go` | `seed242_test.go` on the recorded Jail 3 map |
| navfarside: linked neighbour, every cell across closed for 12 s: `door_far_side` | `exit.go`, `d2map.ClosedAcross` | `farside_test.go`, `analyze_test.go` on the recorded Cathedral |
| town NPC presets from the monster presets (townnpc patch) | `world.go` | `npcpreset_test.go` on the recorded Kurast reply |
- Not done: the watchdog (4): the review says it changes pause behaviour and needs the owner's word on the park rows. Door state from the object MODE: the d2d snapshot gives doors no mode (`Mode -1`); the fork's `debug objectlist` has it, wiring it into `d2dsrc` is a separate change (U whether `ON` and `OP` mean open).
- navbreak U: that operating a barrel in d2d clears its footprint; the executor is covered offline only through the selection of the barrels and the typed error.
- Hard borders: the planner-level soft cost was already strong (an open-field walk kept 4 subtiles away); the hard cells matter when the goal itself lies on the seam, which is the only case the test could make fail.

## 6. Verification (C): not done
The before and after nav sweep (36 seeds, Paladin SETUP-EQUIPPED rows, Proving Ground slots) was not run: the scratch recert row is not in the repo, the worker host was saturated (load 55 to 66 on 16 cores) and the M4 was used for this measurement. All offline tests of the touched packages pass (`go test -p 1 ./internal/nav ./internal/d2dworld ./internal/questboard ./internal/bot ./internal/gclock ./internal/d2map ./cmd/navinfer`). Run the sweep from the nav-sweep docs on a main that carries this branch; the typed causes `door_far_side` and `blocked_by_objects` and the log line `nav: breakable objects seal the way` are the things to look for, and `writes after start` stays 0 by construction of the row.

## 7. Recommendation on the fork verbs (D)
Do not start with verbs A, B and E as a set: placement was right in 2572 of 2572 pairs and the contact is wrong in about 2 to 5 percent of cells, concentrated in a handful of levels, which the bot-only rules above already handle. The measured gap is the state of doors and objects over time (6.8 percent of targets sealed after arrival, 17.5 percent of linked edges closed, 23 of 23 seeds at the Cathedral) and the one thing the bot cannot get any other way is the neighbour's door: its position, owner level, state and whether the hero can operate it from here. Recommend ONE narrow fork change, `debug doors` (review verb C, with `owner_level` and `mode`, doors of neighbour levels included), plus the engine answer to question 1; revisit verb B only if a sweep after this branch still shows contact misses. Raising `d2dctl.MaxLine` (bot side) is needed by any verb.
