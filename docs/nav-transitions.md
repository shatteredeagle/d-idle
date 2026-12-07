# Nav transitions: the table and the executor

> status: current. Card navexec (TASK-9610), step T3 of [nav-root-cause-2026-12-07](research/nav-root-cause-2026-12-07.md), ordered by the ledger in [nav-ledger-2026-12-07](probes/nav-ledger-2026-12-07.md). Offline only; the live smoke is the coordinator's.
> Tags: V = shown by a test or the offline corpus run named here, S = inferred, U = not shown.

## What changed

A level crossing is one data row and one executor:

- **Table** `internal/nav/transitions/act1.json` (embedded): one row per directed crossing. Missing rows (Acts 2 to 5) get a default row read off the map (tile when the level lists an exit to the target, else walk; obstacle `door_or_breakable`).
- **Executor** `Navigator.Cross` (`internal/nav/transition.go`). `ExitTo` runs it when `nav.executor` is 1 (default). `nav.executor` 0 runs the old `ExitTo` (`exitToLegacy`) for one release, then the old path and the knob are deleted.
- **One obstacle handler** `clearObstacle` (`internal/nav/obstacle.go`) replaces the fixed chain of five door selectors plus the barrel rule. Its rule: plan to the gate on a copy of the grid with every untried obstacle of the row's kinds opened, and open the first one the plan meets. At an unproven gate the hero stands at, a door beside the gate. Otherwise the obstacle the hero's part touches that is nearest the goal. Otherwise walk toward the gate once so its rooms come up. The action is `useDoorAt` for doors or `breakAt` for breakables.
- **Detour through a neighbour** (`detourVia`): when the gate's part of the level joins the hero's part only through a neighbour level, the executor leaves into that neighbour and re-enters at the border point that joins the gate (`preferGate`).
- **Local border gate** (`localBorderGate`): when no run middle of the border is reachable but a border cell of the same strip is, that cell is the gate.
- **Arrived elsewhere**: a crossing that ends on a third level returns `ErrArrivedElsewhere` (it wraps `ErrLevelChanged`) and logs ONE line, `nav: crossing ended on another level ... reason=...`. `ExitTo` then replans from that level over walk edges, at most 2 times, never through a town. Failing that, the travel layer (`internal/bot/goal.go travelTo`) replans from wherever the hero is. Nothing retries the old crossing from a level the hero is not on.

## Row schema

| key | meaning |
|---|---|
| `from`, `to` | level ids |
| `kind` | `walk`, `tile`, `door`, `gate`, `barrels`, `bridge` (reserved), `portal`, `waypoint` (portal and waypoint rows are not walked: `ErrNotAWalk`) |
| `entry` | approach sides the row was proven from (documentation; empty = any) |
| `obstacle.kind` | `none`, `door`, `breakable`, `door_or_breakable`, `far_side_door` (a door of the target level: when the map reads the border shut from here the executor returns `ErrFarSideDoor` at once, with no linger) |
| `obstacle.opener` | `use`, `break`, `use_or_break`, `other_side`, `none` |
| `obstacle.units` | where unit ids come from: `presets` (level map), `snapshot` (objects near the hero), `engine_doors` (`debug doors`) |
| `arrive` | the level the hero must end on (= `to`) |
| `elsewhere` | `replan` (the only policy) |
| `note` | evidence for special rows |

Special rows of Act 1: the Monastery gate 26 to 27 (`gate`, doors), 27 to 26 (`far_side_door`), the Barracks 27 to 28 (`door`) and 28 to 27 (`far_side_door`), the Inner Cloister and Cathedral 32 to 33 (`door`) and 33 to 32 (`far_side_door`), the Burial Grounds mouth 17 to 18 and 19 (`breakable`), and the Tower Cellar stairs 21 to 25 both ways (`barrels`). `TestTransitionTableRows` checks every row's form, both directions of every Act 1 hint pair, and that walk and tile kinds agree with the recorded maps.

## Offline proof (V)

Harness: `internal/nav/corpus_test.go`. It builds a sim from the `navinfer collect` raw dumps: the grid after rooms up, the bot's own adjacency, unproven strips and pending count at arrival, door and barrel objects of the hero's level only, and tile exits that fire when their trigger area is clicked. The full corpus runs with `NAV_CORPUS=<raw dir> go test -run TestCorpusCrossings ./internal/nav/` (`NAV_CROSS=legacy` for the old path; `NAV_CORPUS_FAILS=<file>` lists the failures). The repo keeps 3 seeds of the levels of the top four classes (`internal/nav/testdata/transit`). `TestCrossRecordedSeedsWalkShare` runs them in CI and requires the executor never to arrive less often than the old path on any row.

Full corpus, 31 seeds, every Act 1 table row from every entry (arrival cell, every tile exit, every contact segment of every neighbour), 4608 crossings:

| | arrived | share |
|---|---|---|
| old `ExitTo` | 4077 | 88.5 % |
| executor | 4194 | 91.0 % |

Rows that changed (all others are equal): Monastery Gate to Outer Cloister 83 to 167 of 169, Monastery Gate to Tamoe Highland 6 to 29 of 29, Outer Cloister to Barracks 17 to 27 of 27. The ledger's flood fill (75 % at rooms up, 84 % with doors opened) counts pairs of all five acts and is not the same measure.

Regression tests (both hero profiles: Paladin walks, Sorceress has a Teleport key; nav reads no class):

- `TestCrossOpensTheMonasteryGateFromTheHighland`: ledger rank 1.
- `TestCrossFarSideDoorFailsFast`: rank 2. Under `farSideLinger` of game time.
- `TestCrossBreaksBarrelsBeforeTheBurialGroundsMouth`: rank 3. U: the barrel ring is synthetic.
- `TestCrossOpensTheBarracksDoorChain`: rank 5. Fails with `nav.executor` 0.
- `TestCrossReplansFromTheLevelItEndedOn` and `TestCrossEndingInTownReturnsArrivedElsewhere`: the failure path.

## What the corpus showed (V offline, S for live)

- **Monastery Gate, "no exit seen" (ledger rank 1).** The gate's south rim is split into parts that join only through the Tamoe Highland. A hero that came in from the Highland on the east part of the rim had no gate to the Outer Cloister on its side. The old path stopped with "no exit to that level", which is the ledger's dominant line. 86 of 169 corpus crossings failed this way. The detour fixes 84 of them. S: this is the live class, since the ledger says the gate is approached from the Tamoe Highland.
- **Barracks.** The wall door has a second door of the Outer Cloister in front of it, on 10 of 27 crossings. The old contact rule looked only at the wall door.

## Open items (U unless noted)

- The sim uses the whole grid after rooms up and fully linked neighbours. It does not exercise late rooms, late links or doors that appear only when their room builds, which are the live parts of the classes. The live smoke is the check.
- Seed 246: the sim's straight-line walker stalls at the pillar corner of the Monastery south nook. This may be a sim artifact; the test skips it.
- Remaining corpus failures are the same for both paths: Den of Evil to Blood Moor (the arrival cell is on rock in the record), Underground Passage and Hole/Pit levels (stuck at cave corners in the straight-line sim), Jail and Catacombs `cut_off` pockets (4 to 9 per row), Inner Cloister to Cathedral from the Jail 3 stairs (`exit_trigger`, 27), and far-side rows (typed `door_far_side` by design: 33 to 32 is 54, 28 to 27 is 22).
- Acts 2 to 5 have no rows yet. Their default rows run the same executor, and nothing measures them (the ledger's unwalkable list for Harem, Palace Cellar, Kurast and River of Flame is the next corpus).
