# Nav transitions: the table and the executor

> status: current. Card navexec (TASK-9610), step T3 of [nav-root-cause-2026-12-07](research/nav-root-cause-2026-12-07.md), ordered by the ledger in [nav-ledger-2026-12-07](probes/nav-ledger-2026-12-07.md). Offline only; the live smoke is the coordinator's.
> Tags: V = shown by a test or the offline corpus run named here, S = inferred, U = not shown.

## What changed

A level crossing is one data row and one executor:

- **Table** `internal/nav/transitions/act1.json` to `act5.json` (embedded): one row per directed crossing. A crossing without a row gets a default row read off the map (tile when the level lists an exit to the target, else walk; obstacle `door_or_breakable`).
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
- Acts 2 to 5: see the section below (card navact25).

## Acts 2 to 5 (card navact25)

> Tags: V = read off a game table or shown by the corpus named here, S = inferred, U = not shown. Every Acts 2 to 5 row carries `tag` (V or S) and a `note` with the evidence; Act 1 rows have none.

**Generation.** `act2.json` to `act5.json` and `internal/nav/testdata/transition-links.json` come from `go run ./cmd/navtable -levels <levels.txt> -raw <navinfer raw dir>` (levels.txt is the extracted game table; the raw dir is the 31 seeds with `truth.json`). Act 1 was hand-written (no generator in git history) and is not touched. A pair of levels gets a row when levels.txt lists it (`Vis`), or when it is a tile exit (the engine's `warps`) or a linked true border in at least half of the seeds that recorded the level. Both directions are rows. Rows from those tables are tag V; a `Vis` link no seed shows is tag S. The gated and quest-only transitions are a short list written in the generator (`special`), tag S unless the note names the table that shows it. `testdata/transition-links.json` lists the generated pairs (with seeds seen, seeds that recorded the level, and seeds in which the exit is a pocket) so CI can check the rows without the game tables or the corpus.

**What the data decides.**
- `obstacle`: `door` (opener `use`) when door objects stand on the from level in at least half of the seeds (class `door` or kind `door`: Harem 2, Palace Cellar 1 to 3, Stony Tomb, Halls of the Dead, Claw Viper Temple, Maggot Lair, the seven Tal Rasha tombs); otherwise `none` (Kurast, Durance, Acts 4 and 5 caves have no door objects). The default row read `door_or_breakable` for everything.
- `kind` `tile` for a levels.txt Vis or warp link, `walk` for a linked border. `bridge` (reserved kind, now used): the tile exit or border middle lies in an isolated pocket of open ground on the grid after `rooms up` (under 400 cells while the level's main area is at least ten times that) in at least half of the seeds, so the hero cannot walk to it. V for the pocket (component sizes), U for the cause (a bridge, an object state, or the grid): Palace Cellar 1 to Harem 2 and to Palace Cellar 2, Palace Cellar 2 to 3, Harem 1 to Lut Gholein, Kurast Bazaar to the Disused Fane (80 to 95), Upper Kurast to the Forgotten Temple (81 to 97), Causeway to the Disused Reliquary (82 to 99), River of Flame to the City of the Damned (107 to 106). This is the "no door explanation" of the ledger: the stairs sit in 1 to 222 cell pockets (Palace Cellar: single cells), and `unwalkable seeds` was 24 of 24 for each.
- `portal` / `waypoint` (not walked, `ErrNotAWalk`): Arcane Sanctuary (54 to 74; the portal object of Palace Cellar 3 is in 24 of 24 seeds, V; the teleporter pads inside are objects of one level, not a crossing, no row), Duriel's Lair (66 to 72, all seven tombs, to 73: no Vis, no warp in any seed, the stairs come from the staff in the true tomb, S), the Canyon of the Magi (40 to 46 and back by waypoint; no linked border in any seed, S from `act2hints.go`), Durance 3 to the Fortress (102 to 103, a portal object, S), Nihlathak's Temple (109 to 121: no tile or border from any level, S), Throne to the Worldstone Chamber (131 to 132, the object is in 24 of 24 seeds, V) and the act changes 73 to 75 and 108 to 109 (S).
- `gate` (Harrogath west, 109 to 110 and back): V, the border is walkable on the arrival grid (23 of 23 pairs) and shut once the town's rooms are built (0 of 23; 29 cells change); S, the cause is the town's `gate` object (class 449). The obstacle handler only finds door presets, so this gate is not opened yet: follow-up for the executor.
- Door and breakable specials: Travincal to Durance 1 (83 to 100) `breakable`, the Compelling Orb is in 24 of 24 seeds (needs Khalim's Will, S); Kurast Sewers 1 to 2 (92 to 93) `door` with the lever (S).
- The Chaos Sanctuary seals (120 objects in 24 seeds) gate the fight in level 108, not the crossing from 107; the row 107 to 108 is a plain walk (V, linked in every seed) and notes this.

**Names.** levels.txt puts the Kurast levels in Act 3 (ids 75 to 102), the River of Flame and the City of the Damned in Act 4 (103 to 108) and the Durance in Act 3; the rows follow it, so "Spider Forest and River of Flame via the Mephisto stairs" are not one gated pair here: Spider Forest (76) is an open Act 3 level, the River of Flame (107) an Act 4 level reached from the City of the Damned (106).

**Offline proof (V).** Seeds with `truth.json`: 31 (26 recorded Act 2 levels, 24 recorded Acts 3 to 5; levels recorded: Act 2 35, Act 3 28, Act 4 6, Act 5 24; every level of the four acts is in every seed that recorded the act). Two measures, both `NAV_CORPUS=<raw dir>` over every seed:

1. Flood fill (`go run ./cmd/navledger walk -in <raw dir>`, the per-act table): pairs of (entry, exit) of every level visit, walkable on the grid after rooms up (the ledger's measure, "before"), with the table (a row with a door obstacle opens the level's doors; a portal or waypoint row is not a pair), and with the table plus "any open cell within the snap radius of the exit counts as its approach" (S: the nearest open cell alone is often a pocket speck).

| act | pairs | before (rooms up) | with the table | table + any cell near the exit |
|---|---|---|---|---|
| 1 | 4027 | 76.8 % | 92.3 % | 94.0 % |
| 2 | 5132 | 64.2 % | 82.0 % | 90.0 % |
| 3 | 4792 | 79.3 % | 79.3 % | 87.9 % |
| 4 | 367 | 55.3 % | 55.3 % | 72.5 % |
| 5 | 1709 | 93.3 % | 93.3 % | 94.9 % |

2. Executor crossings (`NAV_CORPUS_ACT=2..5`, walkable rows from every entry; `NAV_TABLE=default` removes the Acts 2 to 5 rows, the old state):

| act | crossings (walkable rows, every entry, every seed) | default rows (before) | with the table (after) |
|---|---|---|---|
| 2 | 4080 | 3694 (90.5 %) | 3694 (90.5 %) |
| 3 | 4556 | 3671 (80.6 %) | 3672 (80.6 %) |
| 4 | 401 | 260 (64.8 %) | 260 (64.8 %) |
| 5 | 1778 | 1569 (88.2 %) | 1573 (88.5 %) |

Worst rows with the table (walking hero, V): 40 to 50 Lut Gholein to Harem 1 0 % (`no exit`/stuck, 96 runs), 80 to 95, 81 to 97 and 82 to 99 0 % (the `bridge` pockets), 107 to 106 0 %, 109 to 110 0 % (the gate), 50 to 51 50 %, 107 to 108 32 %, 52 to 53 74 %.

The table does not change what the executor does on a plain row (the default row also tried doors), so the crossing shares are the same; what the rows add is the typed non-walk rows (no 5-minute roam toward a portal), the `bridge` rows that name the unreachable exits, the Harrogath gate, and the check in CI. The flood-fill lift in Act 2 is the door rule applied only to door rows.

**Transitions with no recorded map (U).** Every level of Acts 2 to 5 has a recorded map in 24 or more seeds. These rows have no map that shows them: the portal and waypoint rows (40 to 46, 46 to 40, 54 to 74, 74 to 54, 66 to 72 to 73, 73 to 75, 102 to 103, 108 to 109, 109 to 121, 121 to 109, 131 to 132, 132 to 131); the object states (Compelling Orb 83 to 100, sewer lever 92 to 93, Harrogath gate 109 to 110 and back, the seals); the Duriel stairs, which only exist after the staff is placed. Recording them needs the quest states (fixture recording is not in scope). Levels 133 to 136 (Pandemonium runs, Tristram) and the bonus levels 125 to 127 (no Vis, no warp) have no rows.

**Findings for the executor (not fixed here, out of this card).**
- FIXED (card navbridge): a Teleport hero ended "no path: already there: empty path" beside tile stairs (50 to 51, 51 to 52, 52 to 53, seeds 204/207/246). Cause: after the hop the walk to the gate is empty, and `Cross` tested the distance to the gate from where the attempt started (the pre-hop position), so it dropped the push; it now reads the position after the walk (class-agnostic, no data field needed). Tests: `TestCrossBridgeStairsBothHeroes`. The Kurast pockets (80 to 95, 81 to 97, 82 to 99) have no map in the fixture seeds: not run.
- Act 4 and Act 5: the Harrogath gate 109 to 110 failing `cut_off` was a harness gap (FIXED, card navbridge): the recorded-map loader did not model the `gate` object (class 449), so the obstacle handler saw no door. With it modelled both heroes open the gate by use and arrive (`TestCrossHarrogathGateOpensByUse`); the quest board does not gate the town exit, and whether the real game needs a quest state to open it is U. The City of the Damned to the River of Flame stairs 107 to 106 still stick 6 subtiles short for the walking hero (the pocket); the Teleport hero arrives.

**Tests.** `TestTransitionActs25` (areas, arrive, links, hints, five files), `TestCrossPortalRowsAreNotWalked`, `TestActs25GatedRows` (the gated rows by name), `TestCrossActs25Shapes` (Paladin and Sorceress: Palace Cellar 1 to Harem 2, Kurast Bazaar to Upper Kurast, City of the Damned to River of Flame, Bloody Foothills to Frigid Highlands, on the three fixture seeds in `testdata/transit`), `TestCrossActs25EndsTyped` (every Acts 2 to 5 crossing from the arrival cell arrives or ends with an error).
