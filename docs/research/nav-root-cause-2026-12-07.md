# Why nav keeps breaking: root-cause review (2026-12-07)

> status: current. Card navroot (TASK-8720). Consumer: the next navigation cards and the owner's question "is it our entire nav system?". Docs only, nothing run against a game. Builds on [pathfinding-review-2026-12-04](pathfinding-review-2026-12-04.md) (the review) and [nav-inference-measurement-2026-12-04](../probes/nav-inference-measurement-2026-12-04.md) (the measurement); it does not repeat them.
> Tags: V = read or counted this run (say how), S = inferred from V, U = not shown. Bot repo at origin/main 293c475f9.

## Short answer
Not the whole system. The map reading and the A* planner are sound (V, the measurement: 0 wrong neighbour placements in 2572 level pairs; the 36-seed sweeps reach every Act 1 gate; exitsread: every engine exit of 40 levels is an edge of our graph). What keeps breaking is everything AROUND one level transition: the gate's state (door, barrel, far-side door, neighbour not built), which side the hero comes from, and what to do when the hero is somewhere the plan did not expect. None of that is a modelled, tested object. It is spread over about ten branches of `ExitTo`, five door selectors, the mouth gate, the pocket escape and three travel layers, and each fix was proven on the one seed and the one approach side that failed. So the "one-off" bugs are five recurring classes, and the same pair of levels comes back from another side.

## (a) Taxonomy

Fix counts: about 60 merged nav fixes since 2026-10-26 (V: 111 first-parent merges on main touch `internal/nav`, `internal/d2dworld` or `internal/d2map`; S: the nav fixes among them sorted by card title, one class each). Log counts: lines `"action failed"` with a `nav:` error in the 858 `*.bot.log` files newer than 2026-11-23 under the agent caches (8.2 GB; 202 logs have one; 16443 lines). V by `rg`, but they are LINES, not incidents: a parked chunk repeats the same line, logs of a few runs dominate, and many predate the fix of their class.

| # | Class | Fixes (examples) | Live failures (log lines; earned runs 2604, 2605, sorc 2710) | Recurs elsewhere in 5 acts? |
|---|---|---|---|---|
| 1 | Door and object STATE at a gate: closed door, door owned by the neighbour level, barrels sealing a doorway, door that "vanishes" when its room builds | about 13: toolstrade3/8/10/15/20/45/51, navsweep (seed 104), navsweep2 (Outer Cloister west door), navbot (navbreak, unbuilt doors), doorsverb, monkgatenav #2350, gatedoorlog #2356, farsidetp #2358 | `level 27 from 26` 11581 (Monastery Gate door, 3 run families), `door_far_side` 1404 (32 from 33), `blocked_by_objects` 94, `cut_off` 89; earned b2604: Tower Cellar 4 sealed by class 7 (barrels) | YES, measured: 17.5 % of linked edges are closed along their whole length when read, 6.8 % of reachable gates are sealed once rooms build, all acts (the measurement, V). Act 2 sewers and tombs, Act 5 barricades: S, no sweep |
| 2 | Walk-border (no stairs) inference and timing: neighbour size or contact guessed, link built late | about 12: navexit22, toolstrade2/4/46/50, map2/3/4 (knownedge, warptrigger, exitsread), navfix, nf1, navdodge, gridgrad | `walking out to level N did not change the level` 655 (27: 514, 28: 118), `level 28 from 27` 314; earned a2605: `walking out to level 27` 9 | LOW now: placement 0 wrong of 2572; 2.6 % of true open runs missed, clustered in Spider Forest and Cold Plains (V, measurement) |
| 3 | Unwanted-exit avoidance (mouth gate) and arrival bounce | about 14: fixnav, fixmouth 1 to 4, fixmouthloop, roamleg, mouthfix, navmouth, cpnav, g2gfixmouth, mouthgate, countess3b, toolstrade54, smithfix (bounce) | `click would cross the trigger area of an unwanted exit` 466 (sorc 2710: 8 at the Cathedral), `cause=exit_trigger` 92 | YES (S): any level with two tile exits near each other or an exit next to the arrival point |
| 4 | Stuck, pocket and recovery ladder, including nav's own town-portal escape | about 11: townwedge, fixstall, fixmisc, fixemptyplan, fixstuckfight, teletune3, walksmooth 1 and 2, cellar3gate, navstall, nestfight | `ended in 1` 98 and `escaped ... after a repeated stall` 40; `already there: empty path` 243; earned runs: 12 to 15 `stalled in a pocket, escaping by town portal` each (V), every one then reported upward as a failed exit (e.g. `exit to Tower Cellar Level 3: ... left level 22 for 23 but ended in 1`) | YES: generic, anywhere |
| 5 | Route layer: the hero is on a level the plan did not expect, or the way is not a walk (portal, waypoint-only, boat, quest gate) | about 10: fixwp, wpcooldown, toolstrade27 (town portal is no map edge), exitsread (Uber levels out of the graph), navbarracks, stage1fix, toolstrade52, nf3, `wpOnly` (Arcane Sanctuary), `wpActTown` (boat) | `no route from level A to B` 734: from Tristram (38) 426, Lut Gholein (40) to 73 and 66: 207, Act 2 (44) 45. All three earned runs: 10 to 35 each, `no route from Tristram (38) to Stony Field / Cave 1 / Dark Wood ...` (V) | YES: every portal-only or quest-gated level (Tristram, Canyon of the Magi, Pandemonium, Nihlathak's portal, Uber) and every chicken or portal arrival |

Not nav (V, excluded): `combat: left the game to survive` (90 lines in sorc 2710), tapper and harness stops.

## (b) Verdict: one systemic weakness, not independent bugs

Name: **transitions are not first-class.** A level transition (from, to, kind, gate position, approach side, obstacle state, owner of the door) exists nowhere as data or as a tested unit; it is re-derived at run time by heuristics, and the route graph knows only walk edges.

For (V unless marked):
- The same pairs come back. Monastery Gate 26 to 27: mouthgate, toolstrade, mapverify, smithfix, monkgatenav, then blocker 6 of [sorc-earned](../probes/sorc-earned-2026-12-07.md). Outer Cloister and Barracks 27/28: navfix, toolstrade15, navdodge, navbarracks, stage1fix, toolstrade27, navsweep2, and the open seed 1404 in [nav-stall](../probes/nav-stall-2026-12-05.md) ("the old fix may not cover the east-side approach"). Cathedral 32/33: toolstrade46, toolstrade50, navfarside, farsidetp.
- Fixes are per seed: 24 of the 75 test files in `internal/nav` are named for one seed or one fix (`seed104_test.go`, `fixmouth4_test.go`, `cellar3gate_test.go`, ...); 67 non-test functions are door, gate, mouth, pocket, unproven, linger, far-side or break handlers (V, `ls`, `grep '^func'`).
- Coverage is one route: `tools/provingground/scenarios/navexit.json` has 8 transition rows, all on the Andariel path of Act 1. Nothing walks Acts 2 to 5 or a transition from its other side.
- Failures leave the nav package without their cause: `travelTo` wraps the route error with `%v` (`internal/bot/goal.go:1454`), so `errors.Is(err, nav.ErrNoExit)` is false and the log shows `"cause":"other"` for every Tristram line. `ErrNoExit` also means three different things (no edge in the graph, no gate seen on the map, walk to the gate failed).
- Escape mechanisms move the hero to an unplanned level (town) and the caller sees a failure instead of a replan from where it now stands.
- Unplanned places are patched one by one in the bot: `wpOnly` (Arcane Sanctuary), `wpActTown` (boat), and none for Tristram, which is entered by a portal and has no waypoint.

Against:
- Map truth is mostly right (placement 0 of 2572 wrong, tile exits exact) and A* is not the problem; replacing them would waste the sweeps (the review, section 7).
- Classes 2 and 3 are shrinking: the measured contact errors are small and clustered, and classes 1 and 4 now return typed causes (`door_far_side`, `blocked_by_objects`, `nav_no_progress`; `internal/bot/failcause.go`).
- Some "nav" failures are other layers (combat safety exits, tapper budgets).

So: not a rewrite of nav. What is missing is the transition model and a test that covers every transition from every side.

## (c) Proposal: end the class

| Step | What | Effort (agent-hours) | Removes |
|---|---|---|---|
| T1 | **Transition table**, data per act: every (from, to) with kind `warp`, `walk`, `portal`, `waypoint_only`, `npc_travel`, `quest_gate`. Generated from Levels.txt Vis and Warp (already loaded, `internal/data/levels.go`) and the engine link table (exitsread probe), plus a small hand file for portal and quest edges. Replaces `act1Hints`..`act5Hints`, `portalOnly` and `townLevels`. CI test: the table agrees with Levels.txt and the recorded link dumps for all 5 acts | 6 to 8 (Sonnet) | class 5 data holes; three hand tables |
| T2 | **Replan from anywhere**: one planner over a mixed graph (walk edges, owned waypoints, a town-portal edge from any field level while a portal is carried, the portal edges of T1). `travelTo` asks it from the CURRENT level after every hop, escape or chicken; delete `wpOnly`, `wpActTown` and the waypoint choice inside `ToArea`. Wrap with `%w` and split `ErrNoExit` into `no_edge`, `no_gate_seen` and `gate_failed` | 10 to 12 | class 5; most of class 4's "ended in 1" failures become plain replans |
| T3 | **One transition executor** `Cross(t)` with one obstacle handler: door by object mode and owner level, breakable object, far-side door, neighbour not built (wait on a flag), monsters in the gap (hand to combat). This is steps 1b, 2 and 3 of the review (doors and breakables as planner edges); do them through this interface, one mechanism at a time, deleting one `ExitTo` branch each | 30 to 40 (in the review's estimate) | classes 1 and 2 |
| T4 | **Offline transition CI**: for every transition of T1 and every seed of the navinfer corpus (the worker host has raw dumps of 23 to 36 seeds by 132 levels, arrival grid and grid after rooms up), start the hero at each entry of the level (arrival points of the other transitions, the waypoint), plan and execute against a fake world; pass = arrival, or a named typed cause. A compact fixture subset goes in the repo; the full corpus runs nightly | 16 to 20 | the per-seed test files; the regression net for T2 and T3 |
| T5 | **Live smoke per act**: a fresh character (or one save per act, SETUP, Unverified) walks the act's full transition chain at lockstep 10x on 3 registered seeds, nightly; per-transition time, typed failures, pocket escapes | 8 plus a nightly slot | catches what offline data cannot (live object placement, monsters) |

Order: measure (d) first, then T1 and the T4 skeleton together (cheap, gives the net), then T2 (fast, ends the Tristram and "ended in town" loops), then T3 mechanism by mechanism with T4 green between, then T5. Total about 70 to 90 agent-hours, most of it T3, which the review already planned. Rule from now on (S): a nav fix card must add its case to the T4 corpus, not a new `seedNNN_test.go`.

## (d) Measure first

1. **Per-transition failure ledger** from the existing logs: one row per failure with (from, to, approach side, cause, bot tip), deduplicated per incident; split by tip before and after each class fix. This says which of the five classes is still live on main; the line counts above cannot (about 2 agent-hours, a script, no game).
2. **Offline walk rate on the navinfer corpus**: run a first T4 pass over the raw dumps for all transitions of Acts 1 to 5: share of (transition, seed, entry) that plan to arrival, by class. The first coverage number for Acts 2 to 5 (about 6 hours).
3. **Pocket escapes per game hour and path stretch** (the review's M3): the earned runs show 12 to 15 escapes per run (V); whether that is cut-off maps or planner misses decides how much of class 4 T3 removes.

U: the counts per class are by card title and log line, not by incident; the Tower Cellar and Inner Cloister `no exit` lines of the earned runs belong to classes 1 and 4 (V: barrels at Tower Cellar 4 and a pocket escape at Tower Cellar 2 in b2604) and are being fixed by another card.
