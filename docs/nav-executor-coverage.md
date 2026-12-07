# Executor failures of the transition coverage gate

> status: current. Card navexec2 (TASK-11510), after navcorpus ([nav-corpus.md](nav-corpus.md)). Offline only (the recorded-world sim), no live run. Tags: V = shown by a run named here, U = not shown.

`TestTransitionCoverage` on the committed 20-seed sample, executor `nav.executor` 1, walking hero (the sim hero does not teleport: the Paladin, and the Sorceress without mana). `executor:<class>` = the map allows the walk and the executor failed. V, worker host at nice 19, 2026-12-07.

## Before and after (pairs of the sample, executor failures by act of the from level)

| act | before | after | walkable share before | after |
|---|---|---|---|---|
| 1 | 50 | 39 | 94.7 % | 95.2 % |
| 2 | 26 | 15 | 94.1 % | 94.5 % |
| 3 | 106 | 38 | 80.3 % | 81.7 % |
| 4 | 13 | 8 | 62.9 % | 64.7 % |
| 5 | 97 | 32 | 90.5 % | 95.6 % |
| all | 292 | 132 | 88.3 % | 89.7 % |

By class: no_path 86 to 2, no_exit 23 to 1, other (stuck) 108 to 71, timeout 55 to 38, cut_off 20 to 20. 29 more pairs left the executor column because the seed's map has no way to the target (reason `no_link`, below). 142 pairs that failed now arrive and are in `coverage-baseline.json`.

## Fixed

1. **no_path, 86 pairs (Acts 3 and 5: levels 86 to 89, 113 to 118, 130; Act 2 level 48).** The hero starts inside the read trigger area of an unwanted exit (it arrived by it, tile entries) and the mouth gate refused its first click for good (`click would cross the trigger area of an unwanted exit`). `internal/nav/mouthgate.go`: from inside an area a click that leaves it is sent (`areaEscape`); a waypoint inside the area with open ground beyond it is moved to the first cell beyond (`areaBeyond`; the engine takes the warp for a click inside the area, not for a walk across its edge, U); a waypoint a step away in the area with rock behind it aims at the walk's goal (`areaProgress`). Data: the trigger areas the maps already carry; no class check.
2. **stuck at a wall corner, 37 of the 108 `other` pairs.** The straight line from the hero (not on a cell centre) to the next waypoint grazes a blocked cell and the sim hero does not move; the ladder's side step has no side in a corridor two cells wide. `internal/nav/walk.go`: rung 2 of the stuck ladder first steps 1 to 2 subtiles away from the blocked cell ahead (`wallNudge`). Putting it on rung 1 fixed more pairs but moved the trajectory of two borderline Act 5 walks past the gate's 240 s and regressed them; rung 2 regresses none (V, three variants run).
3. **no_exit, 22 pairs (Act 3 levels 76 to 78, seeds 239 and 243).** The rows are seed dependent ("linked true border in 11 of 24 seeds"); on those seeds the map has no tile exit or border contact between the levels, so there is nothing to walk. The gate now says `no_link` for a `no_exit` failure on a seed whose map has no such entry (`coverage_test.go`, `linked`). It is a reason code, not an allow-list: a pair that arrives still counts, and a `no_exit` on a seed that has the link stays `executor:no_exit`.
4. **Gate under `-race`.** The 20 seeds ran past the package's 10 minute timeout under the race detector (queue job 2399, `go-race failed`); the gate now takes 2 seeds when `raceEnabled`.

## Remaining (132 pairs), with the reason

| class | pairs | where | reason |
|---|---|---|---|
| stuck (`other`) | 71 | waypoint entries and tile entries in Acts 1 to 3 and 5 | the same corner graze where the nudge finds no blocked cell within 2 subtiles ahead, or the nudge trajectory ends in a second corner; the sim moves in straight lines and the engine's pathfinder would route round it (U). Needs a planner clearance model for continuous positions, not a ladder rung. |
| timeout | 38 | 110 to 109 and 110 to 111 (Frigid Highlands, 1200 subtiles wide), 27 to 26 | the crossing is about 1200 subtiles at 6 subtiles a second against the gate's 240 s budget; a stuck costs 2 to 6 s each. Not relaxed. 27 to 26: U (entry pocket of Act 1 level 27, not examined). |
| cut_off | 20 | 105 to 104/106, 106 to 105, 115 to 117, 118 to 120 | `no way out found` from the start cell: a pocket the executor's own map view calls closed while the truth grid is open; needs a recorded map of the level (U). |
| no_path, no_exit | 3 | 228:23>24, 232:86>78, 235:21>20 | one pair each, not examined |

Per-pair lists: `NAV_COVERAGE_OUT=file go test -run TestTransitionCoverage ./internal/nav/`.

## Tests

`internal/nav/execpairs_test.go` (`TestCoverageRegressionPairs`): eleven pairs of the committed seeds in three groups (start inside an area, click beyond an area, wall corner); `TestTransitionCoverage` fails when any of the 142 newly arriving pairs regresses.
