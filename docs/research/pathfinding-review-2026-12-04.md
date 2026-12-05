# Pathfinding and navigation: independent review (2026-12-04)

> status: current. Card navreview (TASK-1631). Consumer: the next navigation cards and the sweepnight metrics. Docs only, nothing was run against a game.
> status (extension, same day): sections 10 to 15 add the five items section 9 left open (Cathedral exit, seed 242, town, Teleport, waypoints); rows 3 and 6 of the table in 1.4, the plan in 6 and the decisions in 8 are updated from them. Extra evidence: the navsweep2 lab directory on the worker host (bot logs and 40 `nav-33-to32` failure maps of sweep 1) and `internal/d2dworld/testdata/seed242`.
> Tags: V = read this run (bot repo at origin/main 92a4445e1; fork source on branch `didle/rebase-20261130`, commit d7e6d7769, which is on the fork remote; the d2bs and kolbot sources fetched from GitHub), S = derived from V, U = not shown. Fork paths are relative to the fork root. Sweep numbers are quoted from [nav-sweep](../probes/nav-sweep-2026-12-03.md) and [nav-sweep-2](../probes/nav-sweep-2-2026-12-04.md); they are exploratory there and stay exploratory here.

## 0. Verdict

1. The bot does not lack a ground-truth channel. The fork already answers `level`, `grid`, `warps`, `warptriggers`, `presets`, `objectlist`, `levelmap`, `levelmonsters`, `layout`, `nearby`, `blocked` (V, `apps/d2d/devctl/debug.cpp:61`). Tile exits (stairs, cave mouths) are exact today. The inference is concentrated in ONE place, walk-across borders, and in ONE time dimension, collision that changes when a room comes up.
2. The largest single inference (which edge a linked neighbour touches, `linkedHypotheses`) exists because the `nearby` verb prints three numbers of a struct that holds a pointer to the whole neighbour level. Printing its width and height is a one-line fork change (section 3, verb A).
3. Door trouble is not missing data either: the engine sends every door preset of every room, built or not, with `room` and `built` (V, `internal/d2dctl/levelmonsters.go:46`), and the bot throws both fields away (V, `internal/d2dworld/world.go:763`). The planner then plans on the grid as it is now and the gate "vanishes" on approach.
4. Recommended shape: keep our A* and the walk executor (they are what the 36-seed sweep proved), replace the border inference by two small read-only verbs, make doors edges of the planner, and type the retry ladder by cause. First step is a measurement that needs no fork change (section 6, M0).

## 1. Architecture today

### 1.1 How the bot learns the map (V)

`d2dworld.World.fetch` (`internal/d2dworld/world.go:328`) runs on a level change, after 60 subtiles of movement, on a pending link and after a door use:

| What | Verb | Truth or inference |
|---|---|---|
| level id, size, act origin, hero position | `debug level` | truth |
| collision, whole level at once | `debug grid 5` | truth for NOW. It is "can a unit stand here" (plus pattern, `components/game/gamedata/level.hpp:177`), so a corridor loses a subtile per side, and the edge row reads blocked until the neighbour is linked, because off-map counts as blocked (`level.hpp:160-171`, S: this is the "strip was `#` on arrival and open after the link" note at `world.go:268`) |
| tile exits and their click and reach areas | `debug warps`, `debug warptriggers` | truth |
| objects of built rooms | `debug presets` | truth |
| objects of ALL rooms incl. doors | `debug levelmonsters` objpresets (and `levelmap` behind `quests.layoutRead`) | truth, but `room` and `built` are dropped at merge (`world.go:763-780`) |
| neighbour levels across an edge | `debug layout` + `debug nearby` + one `debug blocked` per tile of the edge | INFERRED, see below |

What is hypothesised for a border (`internal/d2dworld/border.go`):
- The neighbour's size. `nearby` gives id, dx, dy only, and `layout` never lists the cloister chain (those levels are joined by `walk_links`, Levels.txt Vis with Warp -1, `components/game/gamedata/gamedata.cpp:1875`, not by the act layout). So `placeLinked` invents a rectangle from the offset and our own size (`border.go:113-180`), with an `Alt` second reading that only counts when proven.
- The contact. `adjacent` scans our edge strip and asks `blocked` once per tile across it (`border.go:248-289`); with nothing open it keeps "unproven" frontier cells up to 12 cells inside (`border.go:294-357`) so the hero walks there and hopes the link shows up. `keepBorders` (`world.go:443`) keeps old contacts when a probe round comes back empty.
- Door state. Closed or open is read from the collision cell under the door (`doorAlreadyOpen`, `internal/nav/gatedoor.go:44`), not from the object's mode, which `debug objectlist` prints.
- The future. A door of a room that is not up has no footprint yet (the stamp is applied when the room comes into play, `set_footprint`, `gamedata.cpp:819`), so its cells read open until the hero is near.

`World.FullyKnown()` is true (`world.go:626`): there is no unknown territory on this backend. The exploration code (`internal/nav/explore.go`, the explore branch of `ExitTo` at `internal/nav/exit.go:200-241`) is a leftover of the Game.exe backend and can only burn time here (S).

### 1.2 How it plans (V)

A* over subtiles with a clearance cost, a coarse corridor for large fields (`internal/nav/astar.go:239-248`), then smoothing, resampling and jitter (`internal/nav/nav.go:529-539`). Dynamic cost discs: monsters, blacklisted spots, unwanted tile exits (`penalizeExits`, `nav.go:707`), unwanted border strips (`penalizeBorders`, `nav.go:731`: radius 4, every third cell, a soft cost). Hard blocks come only from the stall memory (`internal/nav/stuckmem.go`). A goal outside a whole grid is clamped to the nearest cell (`nav.go:493-506`). Doors are not in the planner: they are handled by five separate selectors around it (`pickDoor`, `doorBetweenWithin`, `doorOnPath`, `doorOnTheWay`, `contactDoor`, all in `gatedoor.go`) plus `tryDoor` as rung 3 of the stuck ladder (`internal/nav/walk.go:599`).

### 1.3 Level transitions (V)

`ExitTo` (`exit.go:74-343`) is a loop of 8 attempts with about ten branches tried in a fixed order: find a gate, contact door, gate door, leave a pocket, walk to an unproven strip, door toward the strip, cross an unproven strip, explore, walk, contact door again, push through, linger 75 s (`borderLinger`, `exit.go:40`), step off and back, click the tile, mark the gate bad. Arrival is checked by level id only: any level that is neither start nor target ends the call with "left level A for B but ended in C" (`exit.go:114-120`). Above it: `Runner.fail` waits 0.5 to 5 s, or `bot.noExitCoolSec` when the error TEXT contains "nav: no exit to that level" (`internal/bot/loop.go:563`), then escalates; the quest board parks with `no_exit` or `no_path` and lifts both on the same timer (`data/questboard/resume.json`).

### 1.4 Root classes of this week's defects

| # | Defect (evidence) | Root class | Structural fix |
|---|---|---|---|
| 1 | Barracks west or east of the Outer Cloister read as above; gate never scanned (seeds 103, 208, 219; navfix, nav-sweep section 2) | INFERENCE: neighbour size guessed | verb A or B: the engine prints the neighbour rectangle; `linkedHypotheses` is deleted |
| 2 | Outer Cloister west gap is a door that appears when its room builds (13 of 36 seeds fire the rule; nav-sweep-2) | TRUTH NOT USED + timing: the door preset was in the reply with `built false` | predicted door cells in the map from the presets; borders verb reports `state door` |
| 3 | Wrong door in Jail 2 (seed 104); Jail 3 stairs cut off (seed 242, 6 seeds log it): the door DID open, a row of barrels stands behind it (section 11) | HEURISTIC in place of search (104); MISSING CAPABILITY (242): nav cannot break an object | doors and breakable objects as edges of A*; door state from the object mode |
| 4 | Monster goal beyond the grid clamped onto the exit tile (smithfix) | MISSING TRUTH (a monster row has no level) + a silent clamp | monster rows carry their level; a unit goal off the level is refused, not clamped |
| 5 | Monastery Gate walk along the south edge into the Tamoe Highland, "ended in 7" (smithfix section 4) | SOFT COST where a constraint is needed | unwanted crossings are hard cells for the planner and for the click check |
| 6 | Cathedral to Inner Cloister `no exit 32 from 33` (6 seeds, recovers by town portal) | TRUTH OUT OF REACH: the gap is a closed door that belongs to the NEIGHBOUR level; the bot only knows the current level's objects (section 10) | verb B reports the door with its owner level; the bot opens it from this side (U whether the engine lets it) or routes by waypoint |
| 7 | `no_exit` / `no_path` parks, 20 s cool-down, 10 minute lifts | POLICY: retries on a timer hoping the map changed | cause-typed ladder (section 4.4) |
| 8 | `timeout: leaving for level`, `already there: empty path`, `portal led to another level`, link waits | TIMING: neighbour levels build on worker threads (`want_level`, `gamedata.cpp:1953`), rooms come up near the hero | the borders verb says `built false`; the wait becomes an explicit state instead of a linger |

Count by class: inference 1, truth available but unused 1 (class 2), truth out of reach 2 (classes 4 and 6), heuristic and missing capability 1 (class 3), soft cost 1, policy 1, timing 1. S: only defect 1 needed a new verb to be avoided; defects 2 and 3 were avoidable with replies the bot already parses.

## 2. Findings, ranked

- HIGH H1 (V). `debug nearby` omits the neighbour's size although it holds `const Level*` (`level.hpp:148`, `apps/d2d/devctl/debug_lab.cpp:208-214`). Every `linkedHypotheses` case, the `Alt` rule and three of this week's fixes follow from it. Recommendation: verb A now.
- HIGH H2 (V). Planning ignores doors of rooms that are not up; `mergeObjectPresets` drops `Built` and `Room`. Recommendation: step 1 of the plan, no fork change.
- HIGH H3 (V). `penalizeBorders` is a soft cost with a 4-subtile radius sampled every third cell, and a click toward a waypoint is executed by the engine's own local pather, which may cross the seam. Recommendation: hard cells plus a click check, as the mouth gate does for tile exits.
- MEDIUM M1 (V). `Runner.fail` branches on an error string (`loop.go:563`). Recommendation: `errors.Is(err, nav.ErrNoExit)` plus a cause field.
- MEDIUM M2 (V). `no_exit` and `no_path` rows are identical and time-based; no row distinguishes "the engine has not built the neighbour" from "the engine shows an open gap and the walk failed". Recommendation: section 4.4.
- MEDIUM M3 (V). There is no aggregated path-quality metric. `walkTrace` (`internal/nav/trace.go`) has the path length per walk, in the dev image only. Recommendation: section 4.6.
- MEDIUM M4 (V). `ExitTo` holds about ten strategies and the package about 18 duration constants (TTLs, lingers, cool-downs); each was added for one seed. Recommendation: no new constant without a replay test AND a line in the kill list saying which truth would remove it.
- LOW L1 (S). The explore branch cannot find anything on a fully known map; it costs two "fruitless" rounds before `ErrNoExit`.
- LOW L2 (S). A border read costs one control round trip per edge tile per neighbour, repeated every 500 ms during the link wait (`world.go:295-298`). Verb B makes it one reply.

## 3. The key lever: a ground-truth query layer

### 3.1 What the engine knows (V, fork source)

- Every built level has its exact act origin and size (`Level::world_x`, `world_y`, `ds1.width()`, `ds1.height()`, `level.hpp:76`), and `Level::nearby` holds the linked neighbours as pointers with the offset (`level.hpp:148`, filled by `install_level`, `gamedata.cpp:1930-1946`).
- Which neighbour is reached how: `Level::vis[8]` and `vis_warp[8]` (the level record's Vis and Warp columns, -1 means a walk across) and per room `room_flags` with bit `0x10 << n` for vis slot n (`level.hpp:306-310`). This is the game's own answer to "which room holds the way to level X".
- Collision of the WHOLE level exists when the level is built: `Level::walk`, one u16 per subtile, tiles plus object stamps (0x400 objects, 0x800 doors), and `tile_walk`, the same grid before any footprint (`level.hpp:142`, `330`). No preload is needed for terrain. What arrives later is object footprints, stamped per room as it comes up, and re-picked shared edge tiles (`Level::patches`, `level.hpp:134`).
- Preset units of all rooms, with their room: `Level::units`, `unit_rooms` (`level.hpp:277`, `312`). A door's footprint is a centred rectangle of the object's size (`set_footprint`, `gamedata.cpp:819-829`).
- Crossing a border is emergent: the hero walks on, and once it stands inside a neighbour's rectangle it belongs to that level (`World::cross_level`, `components/game/world/travel.cpp:54-76`). There is no exit rectangle for a walk link; the truth is "cells open on both sides of the shared edge".
- The engine's own pathfinder is the original game's LOCAL one: `player_path` = the straight "toward" pather, else a bounded search when the target is under 18 subtiles away (`components/rules/monsters/monsters.hpp:786-800`, used for the hero at `components/game/ai.cpp:69`). It is not a route planner and cannot replace A*.
- `debug rooms up` brings every room into play (`apps/d2d/devctl/debug_level.cpp:431-441`), but it is a writer: it makes the monsters of the whole level. It is SETUP for lab probes, never for the product or a measured run.
- Level builds are asynchronous (`GameData::want_level`, `std::async`), except in lockstep where `wait_for_level_builds` makes the poll block (`components/game/gamedata/gamedata.hpp:51`, `gamedata.cpp:1962`). U: which mode the shipped hero uses.

### 3.2 Verb spec (all read-only, additive, in `apps/d2d/devctl/debug_lab.cpp` or `debug_level.cpp`, one name each in the allow-list at `debug.cpp:61`, one row each in the fork's `docs/control_channel.md`, one `tests/*_d2d.py`)

| Verb | Reply | Engine source | Fork cost | Risk |
|---|---|---|---|---|
| A. `debug nearby` gains two columns (or `debug links` to leave the old reply alone) | `<level>\t<dx>\t<dy>\t<w>\t<h>` per linked level; `links` adds a JSON row per vis slot: `{slot,to,kind:"warp"\|"walk",warp:<index or -1>,built,dx,dy,w,h,rooms:[<room index>]}` | `Level::nearby`, `vis`, `vis_warp`, `room_flags`, `walk_links` | A: 1 line. `links`: about 40 lines | none: prints existing fields |
| B. `debug borders` | JSON: `{level,unit:"subtile",borders:[{to,built,side,runs:[{x0,y0,x1,y1,state:"open"\|"door"\|"object",door:<objectlist index or preset index>}]}]}`. A run is a maximal stretch of the shared edge where terrain is free on both sides (`blocked_here` with 0x09 on each level); `state` says whether a door or object stamp (0x800, 0x400) or a door preset of a room not up lies on it | `Level::nearby`, `blocked_here`, `walk`, `units`, `unit_rooms`, spawning `rooms_up` | about 80 lines | low: pure reads; the only judgement is the run rule, covered by a test on seeds 103, 207, 208 |
| C. `debug doors` (or three fields more on `objectlist` and objpresets) | per door, built or not: `{index or -1,preset,class,x,y,room,built,mode:"NU"\|"OP"\|"ON",locked,foot:[x0,y0,w,h],blocking}` | `Level::units`, `npcs` (size, stamp, mode), `rooms_up` | about 50 lines | low |
| D. `debug grid 5 final` | the grid with the footprints of all PRESET objects applied as if their rooms were up; `D` for a door cell | `tile_walk` + `units` + object sizes | about 40 lines | medium: random object groups (barrels) need the room RNG (`object_collision`, `level.hpp:440`, used by `tools/drlg-dump`) and must not touch the live seeds; recommend presets only |
| E. monster rows carry their level | `level` field in the monster JSON | the fight's level and the neighbours in play (`components/game/world/tick.cpp:875`) | about 5 lines | none |
| F. `debug path <x> <y>` | the subtile points `player_path` would take from the hero now, and where it stops | `ai.cpp:69` | about 20 lines | low. It predicts one click, nothing more |

Whole set: about 2 agent days in the fork (code, tests, doc rows), about 240 added lines, no engine struct or behaviour change, so the rebase surface is the verb list line and two devctl files. C is optional if the bot computes footprints from objects.txt itself; D and F are optional.

### 3.3 What each deletes from the bot

- A or B: `linkedHypotheses`, `Placement.Alt`, the size guess in `placeLinked`, the fallback spans in `adjacent`, and tests that pin guessed geometry. With B also: the per-tile `across` probes, `scanInward`, `Unproven` cells, `unprovenTarget`, `unprovenGates`, the unproven-strip crossing and `lingerAtBorder` in `ExitTo`, `keepBorders`, `pendingGate` as a guess (the reply says `built`), `GateCells`-style ideas.
- C (with doors as planner edges, section 4.2): `pickDoor`, `doorBetweenWithin`, `gateDoorReach`, `gateDoorTouch`, `gateDoorNear`, `doorOnTheWay`, `doorOnPath`, `contactDoor`, `openContactDoor`, `openGateDoor`, `openDoorToward`, `doorAfterShortWalk`, `doorAlreadyOpen` by cell.
- E: `Navigator.OffLevel` as a heuristic on a point and the clamp path for unit goals.
- F: nothing at once; it lets the click checks (`mouthgate.go`, border check) test the engine's real walk instead of a straight line.

### 3.4 What the layer does NOT fix

Timing outside lockstep (a neighbour that is not built yet is still not there; the reply only says so), monsters standing in a gap, random objects placed when a room comes up, a door that will not open (seed 242, cause U), danger and combat interrupts, and the semantics of a click (the engine walks its own local path to the clicked point). It also does not make a wrong route choice right: the level graph (`internal/nav/route.go`) is a separate table.

### 3.5 Prior art (V, fetched this run)

- d2bs `ActMap::GetExits` (`Map/Diablo_II/ActMap.cpp`, repo noah-/d2bs): calls `AddRoomData` on every Room2 that has no Room1, so it holds collision for rooms the player is nowhere near; tile exits come from preset units of type 5 (`FindRoomTileExits`); walk links come from `pRoom2Near` rooms that belong to another level, with the EXACT rectangles of both rooms, and `EdgeIsWalkable` samples both sides of the shared edge (`FindRoomLinkageExits`). The exit is the middle of a walkable run. This is our `adjacent` scan with one difference: nothing about the geometry is guessed.
- kolbot `Pather.js` (repo kolton/d2bot-with-kolbot): `moveToExit` reads `getArea().exits`; a linkage exit is walked to and then the nearest room of the target area is the next goal; a tile exit is used with `useUnit`, which waits up to 3 s for the area id and retries 3 times with a one-tile random move. Doors are not chosen up front: `openDoors` runs at every walk step and opens any door within 4 of the next node and 9 of the hero, waiting for mode 2. `moveTo` retries 3 times with a recomputed path. `getPath` is d2bs's own A* over game collision, not the game's pather.
- What to copy: exact rectangles and both sides' collision before deciding where the gap is; doors opened reactively by object mode on the path; transitions confirmed by area id with a small fixed retry count; failing upward quickly. What not to copy: attempt caps that fail a walk that is making progress, and anything that assumes Teleport.

## 4. Robustness after the truth layer

### 4.1 The planner
Keep our A* on the subtile grid (the engine has no global path; the sweep proved ours). Change its inputs, not its core: (a) the grid is truth-now plus predicted door cells; (b) cell classes are open, wall, door (passable at a fixed cost, carries the door id) and unwanted crossing (not passable unless the goal lies on it); (c) the result lists the doors on the path in order.

### 4.2 Doors
One rule replaces the selectors: the executor operates the next door of the path when it is within reach, checks the object's mode from `objectlist` (not a collision cell), up to 3 tries; a door that will not open becomes a wall for this call and A* replans, which picks the other door by itself (seed 104) or reports a true cut-off with the door named (seed 242). Test both builds as today (the rule is geometry; no class in it).

### 4.3 Arrivals
After a crossing, confirm the level id (as today) and add two checks: the arrival point lies within a few subtiles of the reported contact run or warp (else log `arrival off the contact`, a map bug), and the first plan after an arrival treats the way back as an unwanted crossing. S: this is the arrival-bounce class of smithfix, 21 lines at the Monastery Gate.

### 4.4 Stuck detection and the retry ladder
- Today (V): the walk has a still-time watchdog and a six-rung ladder (re-click, side step, block and replan, door, wide side step, hop, `walk.go:570-600`), a pocket escape by town portal (`walk.go:499`), and `ErrStuck` after `MaxRecoveries`. `ExitTo` is bounded by 8 attempts and twice the walk timeout; its only progress measure is "30 subtiles nearer after a timeout" (`exit.go:17`).
- Missing: one progress measure for the whole leg. Recommendation: remaining path cost to the gate (`PathCost`, `internal/nav/pathcost.go`), sampled every 5 game seconds; no decrease over a window ends the leg with a typed cause and a dump. That replaces attempt counting as the outer bound.
- The park policy is not principled today: two codes, one timer, and the text says the retry hopes "a map that the hero has meanwhile opened up" gives a way. With the borders reply the cause is known:

| Cause (from the engine reply) | Action |
|---|---|
| neighbour `built false` | wait on that flag, bounded in game seconds; no failure counted |
| run `open`, walk failed | replan with the stall cells hard; second failure: the other run or route |
| run `door`, door will not open | alternative door by replan; none left: park `door_stuck` naming the door, timed retry is reasonable (U cause) |
| no run toward the level at all, level built | a data or engine bug: park at once with the dump, no timed retry (it cannot heal) |
| gap occupied by monsters | hand to combat, not a nav failure |

### 4.5 Testing
- Replay corpus: every `D2BOT_NAV_DUMP` file with `Raw` (the engine's own replies) is a test by being dropped into a directory; one table test loads them all with `nav.LoadNavDump` and asserts "a gate is found and a plan reaches it, or the named cause is right". Today each dump needs a hand-written test (`seed104_test.go`, `seed207_test.go`).
- Differential (section 6, M0): inferred map against the engine's truth for every level of Act 1 and 2 on N seeds. Once verb B exists this becomes a permanent nightly check of B against the offline scan of both grids.
- Property tests on random room graphs (rooms, walls, doors, two levels sharing an edge): a plan exists exactly when the door graph connects start and goal; the door order of the plan is executable; no plan crosses an unwanted crossing; replanning after a door fails terminates.
- Sweep metrics for the nightly segment sweeps, per transition (from, to) and per seed: game seconds from the `ExitTo` call to arrival (p50, p95); path stretch = distance walked / optimal path length on the final grid; replans per 100 subtiles; peak stuck rung; doors operated against doors on the optimal path; `ExitTo` attempts; wrong-level arrivals; link wait; parks by cause; count of each nav error string. Gates worth having: zero wrong-level arrivals, zero `no exit` where the engine reports an open run.

## 5. Performance and how it looks

- U: time walked against optimal has never been measured; there is no stretch number to quote. The metric above is the first thing to add.
- V, waste that is visible in the sweeps: `no exit to that level` 7 to 122 times per seed before the contact-door rule; five tries about 100 s apart by design (`noExitCoolSec`); 75 s lingering at a strip; link waits; `timeout: leaving for level` on 12 seeds; town-portal escapes from pockets; a 10 minute park.
- To a watcher these are the worst moments: the hero pushes at a wall, walks to a door in another wall, stands still for 20 s, or leaves by portal with no reason shown. The path itself is deliberately jittered when the quality knob is below 1 (`nav.go:537`). For an idle game the direction should be: straight purposeful legs, a door visibly opened on the way, and a pause that states its cause (the typed causes of 4.4 are also the text for the watch page).
- Town navigation was not reviewed in depth (U). It uses the same planner; the truth verbs change nothing there except the town gate, which is a border like any other.

## 6. Ranked plan

M0, first, no fork change, about one agent day (Sonnet, lab slot with SETUP verbs, not a measured run): for 36 seeds and every Act 1 and Act 2 level, `debug goto` the level and record the bot's view (`cmd/d2dmap`, or a `NavDump`); then for each neighbour `debug goto` it and take `debug level` (true origin and size) and `debug grid 5 raw`. Compute offline: (i) share of level pairs where the bot's placement has the wrong edge or extent; (ii) share of contacts that differ from the both-sides scan by more than a tile; (iii) cells that change between the arrival grid and the grid after `debug rooms up`, and how many lie on the bot's exit path (the door problem's size). Existing pieces: `tools/probes/linkprobe.py`, `edgeprobe.py`, `gridwhole.py`, `exitscmp`, and the fork's offline `tools/drlg-dump <seed> <level> collision`. The three numbers decide how much of the defect stream is inference and order steps 2 and 3.

| # | Step | Cost | Value | Risk | Kill list after it is green on two sweeps |
|---|---|---|---|---|---|
| 1 | Use what is already sent: keep `built` and `room` of door presets, predicted door cells, door mode from `objectlist`, hard unwanted crossings, typed `ErrNoExit` check in `fail` | 2 days, bot only | removes classes 2, 5 and half of 3 | low; replay tests exist for seeds 104 and 207, replay data for 242 | `contactDoor` as a special case, `doorAlreadyOpen` by cell, the string match in `loop.go` |
| 1b | `navfarside`: far-side door cause, no linger, waypoint at once; lab probe (section 10) | 1 day, bot only | removes the 75 s push at a wall and five failures per occurrence | low | the unproven-strip linger for a fully closed strip |
| 1c | `townnpcpreset`: town NPC presets from `levelmonsters` (section 12) | 1 day, bot only | Act 3 town works without `rooms up` | low; S until one reply is read | `pre.rooms_up` in town drill rows |
| 1d | `wptables`: one waypoint table, or a test that the two copies agree (section 14) | half a day, bot only | a drift cannot reach a run | none | one of the two tables; `wpRetryWindow` with the deprecated cool-down |
| 2 | Fork verbs A, B, E and the bot reader | 2 days fork, 2 days bot | removes class 1 for good, answers class 6, makes waits explicit | low; additive verbs | `linkedHypotheses`, `Alt`, `across` probes, `scanInward`, unproven strips and their three `ExitTo` branches, `lingerAtBorder`, `keepBorders`, `OffLevel` heuristic |
| 3 | Doors as planner edges, and breakable objects the same way (`navbreak`, section 11) | 3 + 2 days | removes class 3; one door rule | medium: touches the planner field; guarded by the replay corpus and property tests | `pickDoor`, `doorBetweenWithin`, `doorOnPath`, `doorOnTheWay`, `openGateDoor`, `openDoorToward`, `doorAfterShortWalk`, the three reach constants |
| 4 | Cause-typed ladder and leg progress watchdog | 2 days | parks become rare and explainable; less dead time | medium: changes pause behaviour; needs the owner's word on the park rows (user-sourced policy) | `noExitCoolSec`, `exitCooldown`, `markNoExit`, one of the two park rows |
| 5 | Nav metrics in the nightly sweep, auto replay corpus, property tests | 3 days | the regression net that lets steps 2 to 4 delete code | low | hand-written per-seed tests fold into the corpus |
| 6 | Optional: verb F as click predictor, verb D | 1 to 2 days | fewer wrong-level clicks; exact future grid | low | parts of `mouthgate.go` straight-line checks |

Order: M0, step 1 and 1c at once (independent), then 1b and 1d; step 5's metrics before step 2 lands so the effect is measured; then 2, 3, 4.

## 7. What not to do

- Do not replace A* with the engine pather, and do not rewrite `ExitTo` in one go. Remove one branch per step and run the sweep between; the 36-seed result is the asset.
- Do not remove the retry and park net before step 2 has two green sweeps; it is what turns unknown classes into lost time instead of lost runs.
- Do not use `debug rooms up`, `debug goto` or `debug warp` outside lab probes: they are writers.
- Do not add another distance constant or hypothesis (the reverted `GateCells` is the pattern) without a line saying which engine fact would make it unnecessary.
- Do not keep a silent fallback to inference when a truth verb is missing: log it as an error and count it, or the old code never dies.
- Do not post or upstream any of the verbs; they are fork-only.

## 8. Owner decisions

1. Approve the fork verb work (A, B, E; C, D, F optional)? Proposed: branch `didle/navtruth-20261204` cut from `didle/rebase-20261130`, card resource `fork-branch:didle/navtruth-20261204`, committed and pushed the same day to the private fork remote only; nothing goes to GitHub or upstream, and no patch text enters this repo.
2. Are these verbs plain READs available in the shipped engine without `--lab-verbs`, like `levelmap` and `levelmonsters` (ADR 0022 precedent), including door presets of rooms the hero has not seen? The alternative is to keep them lab-only and use them just for the nightly differential.
3. After step 2 is green on two sweeps, delete the inference code (the kill lists) or keep it as a fallback for stock d2d? Recommendation: delete; the product ships our engine, and dead fallbacks are where this week's special cases live.

## 10. Cathedral back to the Inner Cloister (`no exit 32 from 33`)

Root cause (V from the seed 238 bot log of sweep 1 and its four failure maps; S for the last step):
- It is a walk border, not a stair. `debug warps` in the Cathedral lists one warp, to Catacombs 1; `debug nearby` lists `32 4 34` (the Inner Cloister starts 4 tiles east and 34 tiles south of the Cathedral's origin, so it lies below the whole south edge). The fork's own comment names it as a walk link (`gamedata.cpp:1873-1874`).
- The gap is a Door object owned by the Inner Cloister. Going IN, the same run logs `nav exit to 33 gate (51,2) border true`, then `a door shuts the unproven border gate, opening it ... door (51,0)`, `door used`, and the Cathedral arrives with `1 adjacent entries`. In the Cathedral's frame that door is at x 71, one row past the south edge: exactly the contact x 70..73 that nav-sweep-2 probed.
- Coming BACK without having passed that door in this game (the hero reached the Catacombs another way and walked up the stairs 34 to 33; the failing action is `travel to Tower Cellar Level 3`), the door is closed. The Cathedral's last row then reads blocked along its whole width (V: row 169 is `#` in all 140 columns, d2d's own `debug grid 5` agrees cell for cell), because "can a unit stand" looks one subtile across the edge into the neighbour (`level.hpp:177`).
- The bot cannot see the door: `debug presets`, `objectlist` and `levelmonsters` describe the CURRENT level only, so `contactDoor` and `openDoorAtGate` find no door class near the strip (the nav-sweep-2 note "no door preset within 30 subtiles" is this). `linked [32]`, `adjacent 0`, `unproven 71`: it then tries the frontier cells (100,168), (70,168), (40,168) as unproven gates and lingers at (40,168) for 75 s pushing at a wall (V: `lingering at an unproven border ... at (40,168)`, `stuckFor` 44 s to 183 s). (70,168) is the right spot; the push fails because the door is shut.
- What mis-selects first: nothing picks wrongly between exit kinds; `ExitTo` has no gate at all and falls through to the unproven-strip branch, which has no notion of "a door on the other side".
- Why a retry "succeeds": it never succeeds on foot. After `timeout`, `no exit`, and `nothing new since the last search` (five failures), the step escalates to a town portal and the next route uses a waypoint or enters the Cathedral from the Inner Cloister side, which opens the door for the rest of the game. Arrival coordinates do not differ by direction; the door state does.
- A second defect shows in the same log: right after a 32 to 33 crossing the hero is back in 32 and in 33 again within three log lines (an arrival bounce at the door, the smithfix class).

Severity: MEDIUM on this route (time only, 6 of 36 seeds), HIGH as a class: every walk link whose door sits on the far side fails the same way from the near side, in any act. Lowest-risk fix, in order: (1) bot only: a contact or unproven strip toward a linked level that is closed along its whole length, with no own door near, is reported as cause `door_far_side`, the 75 s linger is skipped, and the travel layer takes a waypoint or portal at once; (2) lab probe (U today): standing at (71,168) in the Cathedral, does `debug objectlist` or the unit snapshot list the neighbour's door, and does an interact or a plain click on it open it? If yes, `contactDoor` only needs the neighbour's doors; if no, the engine needs a fork fix, because a player can open that door from inside; (3) verb B carries the door and its owner level. Route choice is a separate waste: walking Cathedral, Inner Cloister, Jail, Barracks to reach a leveling area while the hero owns waypoints.

## 11. Seed 242, Jail Level 3: the door opens, barrels wall the doorway

Root cause (V from `internal/d2dworld/testdata/seed242/nav-31-to32.json.gz`):
- The hero stands at (268,173) in a room whose south side is a solid band (rows 174..190); the stairs to the Inner Cloister are at (265,190) on the far side, reached through the west door at (235,165) and the open column x 215..233.
- The door cell (235,165) and the cell west of it (234,165) read OPEN in the failure map. The door is not stuck. The nav-sweep-2 reading "still reads blocked after its use" is wrong (S: it looked at the first blocked cell on the line).
- Four objects stand in a north-south line one subtile behind the door: classes 7, 11, 7, 7 at (233,162), (233,164), (233,166), (233,168). Classes 7 and 11 are the barrel and the exploding barrel (V, fork `components/game/objgroups.cpp:356-379`: the random barrel group, "1 in 4 an exploding barrel"). With the plus-shaped stand test the single free subtile between two barrels, (233,165), is not standable, so the doorway is sealed.
- This is a random object group placed when the room comes up, not a preset: no verb can predict it before the hero is near. It is not the seed 104 family (no wrong door) and not a one-sided door.
- The planner has no notion of a breakable object. `internal/nav` has no code that operates a barrel (V: the only mention is a log comment at `gatedoor.go:400`). A player smashes them.

What the planner must do: treat objects that an operate removes (barrels, urns, crates: by objects.txt operate function, a data column, not a class list) like doors in section 4.2: passable at a cost, the executor operates each one on the path and reads the grid again. An exploding barrel costs life; cost it higher and stand off. U: that operating a barrel in d2d clears its footprint (the fork has the object and its stamp; not run here).

Severity: HIGH as a class. In Act 1 it costs a park on 6 of 36 seeds. Barrel groups also spawn in the Act 2 sewers and tombs and Act 5 (S, game knowledge), and Act 5 adds barricades that must be destroyed; none of that is covered by a sweep. It fails loudly (`cut_off`, a park), not silently.

## 12. Town navigation

How it works (V): there is no town map data in the repo. The town is a level like any other: grid and presets from the engine, the same A* and walk executor, the same stuck ladder (nothing town-specific; Teleport is refused in towns). `internal/town/acts.go:36-47` is the only per-act table: NPC classes by role and the waypoint object class; its header says acts 2 to 5 are "UNVERIFIED in the running client". A chore finds its NPC in the unit table and walks to the unit; when the NPC is not listed it walks to a preset position (`approach`, `internal/town/npc.go:128-142`; `presetPos`, `npc.go:582-604`); with no preset it returns `ErrNoNPC` without moving.

Findings:
- HIGH T1 (V + S), silent on the Act 3 path. In d2d an NPC exists only once its room is up; in Kurast Docktown 9 of 48 rooms are up on arrival, so Ormus, Meshif, Alkor, Asheara and Cain are missing (V, fork `debug_level.cpp:427-430`; quest-drill-matrix item 48: `npc not found or not reachable` for Ormus "repeats in every Act 3 drill ... the chores fail and the run goes on"). It was closed by the SETUP verb `pre.rooms_up` in the drill rows (item 59), not in the bot. On d2d the preset fallback has nothing to return: `debug presets` rows become object presets (`world.go:362`) and `mergeMonsterPresets` keeps only kind `superunique` (`world.go:739-741`), although `debug levelmonsters` also sends every monster-type preset unit with id, position, room and `up` (kind `monster`, fork `debug_level.cpp:191-203`). S: a town NPC is such a unit, so the position is already in the reply; U until one Kurast reply is read. Lowest-risk fix (bot only): in a town level keep the `monster` presets whose id is an NPC class of `town.Acts` as NPC presets. An uncheated hero in Act 3 cannot shop, heal or hand in before this; the product path differs from the drilled path.
- MEDIUM T2 (S). The same room rule applies to any large town: Lut Gholein (palace, Greiz by the sewers, Meshif at the docks), Harrogath (Anya, Nihlathak's corner). Act 1 and Act 4 are small enough to be up on arrival (U, not measured).
- MEDIUM T3 (V). Act changes and special arrivals have no navigation proof: the Meshif and Warriv travel menus are tagged U (`internal/quest/act2_menus.go:32-34`); nothing in `internal/quest`, `internal/town` or `internal/nav` handles Anya's red portal (V: no match for the name outside `internal/boss/act5.go`). Arrival points after a boat or caravan trip are whatever the engine gives; the first `fetch` handles them like any arrival.
- LOW T4 (V). The Harrogath gate is covered by a name rule: an object that is selectable and named "gate" counts as a door (`gatedoor.go:356-361`, V lab drill.act5.siege). It is a string match on an object name; move it to a data column.
- LOW T5 (V). `knownWaypointPos` holds one absolute Lut Gholein position from one seed and `knownWaypointRel` three relative ones (`internal/nav/act2hints.go:22-36`); the comment says first guess only. They go stale if a town preset changes; the objpresets reply makes them unnecessary.

## 13. Teleport

How it works (V): Teleport is used when a key is bound (`teleKey`, `internal/nav/telecap.go:5`; wired from the fighter in `cmd/d2bot/telewire.go:17`). Callers: `ExitTo` toward a tile exit only (`exit.go:244-248`, never toward a border), the explore leg (`explore.go:70`, dead on d2d, section 1.1), and `TeleportTo` for boss scripts and islands (`internal/nav/teleport_islands.go:32`, a hop graph with a bounded number of blind casts). A plain `GoTo` or `walk` never hops. A hop picks a cell from OUR grid: the cell of the planned walk path farthest inside range (`pathHop`, `teletune.go:121`), else the walkable cell nearest the target (`hopCell`, `teleport.go:81-108`); walls in between are ignored on purpose, as the game does. It is cast only when it pays (`hopWorth`, `teletune.go:41`: skipped walk longer than the break-even leg, mana above a reserve), on levels where the game allows it (`TeleportOK`, `telewire.go:23-27`: towns and rule 0 refused, the clear-line level, Duriel's Lair, left to walking). The result is checked by position: under 2 subtiles of movement marks the cell bad, three such hops in a row end the teleporting and the walk takes over (`teleport.go:137-199`). Range 18 and mana 24 are defaults; the cost follows the skill data.

Findings:
- LOW P1 (V). `hopAt` and `teleportToward` do not check the level id after a cast; a hop that changed the level would be read as "moved" and the loop would aim at old coordinates. S: unlikely, a hop lands on a cell of the own grid and a landing takes no warp; add the check anyway (two lines).
- LOW P2 (V). A hop target is "walkable in our grid now"; a cell that a later object or a monster occupies makes the cast do nothing. Handled by the bad-cell count; cost is one cast and 700 ms.
- LOW P3 (V). `db.SkillByName("Teleport")` (`telewire.go:33`) is a skill name in Go; the build rules ask for it in the profile.
- INFO. Paladin: Charge is a combat skill row (`internal/combat/classdata/skills.json:22`) and Vigor only a hotkey in the profiles; no Go code in `internal/nav`, `internal/bot` or `internal/combat` switches to Vigor or uses Charge to travel (V, grep). The Paladin walks. A travel aura is a cheap speed win and belongs in the profile.
- Prior art: kolbot `moveTo` asks `getPath` with a teleport flag and 40-subtile nodes, calls `teleportTo` per node, and on a failed node recomputes the path with shorter nodes (`rand(25,35)`) up to 3 times (V, fetched). S (from memory, not fetched): `teleportTo` casts up to 3 times and checks the distance to the node. Our design is the same idea with a position check and a walking fallback; nothing to copy.
- Silent failure risk in Acts 2 to 5: low. Every failure path ends in walking. The Arcane Sanctuary is the one level where walking cannot replace it for a non-teleporting class (pads, `internal/nav/pads.go`, not reviewed).

## 14. Waypoints

How it works (V): `TakeWaypoint` (`internal/nav/waypoint.go:93-171`) walks to the level's waypoint object, opens the panel, then either sends the fork's waypoint verb (`verbWaypoint`, `waypoint.go:425`, when the input planner is on and the backend lists the capability) or clicks the act tab and the row at fixed 800x600 pixels (`wpPanel`, `waypoint.go:41-49`). The verdict is the area id; a dead row "does nothing" and returns `ErrNoWaypoint` after the wait. Which waypoints the hero owns: the quest reader's view (`activeWaypoints`, `internal/bot/waypoints.go:63-93`), which on d2d is the LIVE bits of the engine's progress dump (`internal/d2denv/quest.go:68-78`, merged over the save in `cmd/d2bot/task.go:229-245`), plus what this process touched (`wpState.touched`, in memory). With no reader, `known` is false and every trip is tried (`wpTripWorthTrying`, `waypoints.go:120-126`). Waypoints are touched in passing within 70 subtiles (`touchWaypointHere`). `ToArea` (`exit.go:722`) takes a waypoint only when the route is longer than one hop and the current level has one; the bot's travel prefers a jump when more than 3 hops remain (`internal/bot/task.go:1402-1420`).

Literals that can go stale:
- `wpLevels` (`waypoint.go:15-21`): the 39 waypoint levels in panel order, by hand. The same order is the Levels.txt Waypoint column that `internal/data/levels.go` already loads. Only Act 3 has a test against other data (`act3hints_test.go:52`). A swapped pair would click another level's row; the area check compares against the requested level, so it fails as `ErrNoWaypoint` (after the hero has travelled to the wrong area) and is then remembered as "not activated" for 10 minutes (`wpFailedFor`). Fix: derive the table from the data, or a test that compares all five acts.
- `wpPanel` pixels: verified live for tab 0 and rows 0..6 per the comment, rows 7 and 8 and tabs 1..4 by drill D-wp; bypassed by the verb. Stale only if the resolution changes.
- Waypoint object classes: `ObjWPAct1..5` in `internal/town/acts.go` (one class per act) against `d2map.IsWaypointObject`; several acts have more than one waypoint class in the game (S), so the town table is narrower than the nav test. Only Act 1 is verified live.
- `knownWaypointPos`, `knownWaypointRel` (section 12, T5).
- `nav.wpCooldownSec` is deprecated at 0 but `wpRetryWindow` (8 s) and the second click round still exist for it.
- `wpFailedFor` 10 minutes: a trip that failed for another reason (panel did not open, a monster) blocks that waypoint for 10 minutes.

Findings:
- LOW W1 (V). The owned set is ground truth already (live bits, above); "the click did nothing" is only the fallback when the reader fails. The weakness is two hand-kept copies of the waypoint list that must agree: `nav.wpLevels` (panel order, `waypoint.go:15`) and `saves.waypointTable` (save bit order, `internal/saves/progress.go:114`; `questmem.WaypointBit` is derived from it, V `internal/questmem/questmem.go:173-179`). A drift between them reads a wrong bit or clicks a wrong row. Fix: one table derived from Levels.txt, or one test that compares both for the 39 levels.
- LOW W2 (V). Difficulty is handled by `wpKey.diff` and the reader's `diff` argument; the panel is the same on all three. Not exercised beyond Normal (U).
- LOW W3 (V). `ToArea` falls back to walking when the waypoint fails; across acts it returns `ErrNoExit` (documented). Act changes by waypoint tab are in the click path (the act tab is clicked) and in the verb.
- Silent failure risk in Acts 2 to 5: low for the mechanism (the area id is always checked), medium for cost: an unverified table row or class shows up as repeated `ErrNoWaypoint` and long walks, not as a wrong action.

## 15. What changes in the plan and the decisions

New draft cards (added to the table in section 6):
- `navfarside` (step 1b, bot only, 1 day): cause `door_far_side`, no linger, waypoint or portal at once; plus the lab probe of section 10.
- `navbreak` (step 3b, with doors as edges, 2 days): breakable objects as planner edges; replay test from the seed 242 map.
- `townnpcpreset` (step 1c, bot only, 1 day): town NPC presets from the `levelmonsters` reply; an Act 3 drill row WITHOUT `pre.rooms_up` as the test.
- `wptables` (step 1d, bot only, half a day): one waypoint table or a test that the two copies agree for all five acts.
- M0 gains two columns: per level, walk links whose both-side scan is closed along the whole edge (the far-side door class), and stairs or gates sealed by objects after `debug rooms up` (the barrel class). Run it for Acts 1 to 5, not only 1 and 2: the town and door classes above are exactly what the Act 1 sweeps cannot show.

Decisions: 1 and 3 stand. Decision 2 widens by one point: verb B must name the owner level of a door on a border. New question for the owner inside decision 1: if the lab probe shows that d2d does not let the hero open a neighbour level's door from this side, that is an engine behaviour gap against the original game and needs a fork fix (gameplay code, not a verb); approve that in the same branch or as its own.

What to fix first, by risk on paths no sweep covers: `townnpcpreset` (Act 3 town is unusable for an uncheated hero), then `navbreak` and `navfarside` (loud but frequent), then `wptables`.

## 9. Not done (first pass; items 1, 2 and the town, Teleport and waypoint reviews are now in sections 10 to 14)

Nothing was run: no sweep, no differential, no fork build. Still open after the extension: whether the hero can open a neighbour level's door from the near side (section 10, lab probe), whether operating a barrel clears its footprint in d2d (section 11), one Kurast `levelmonsters` reply to confirm the NPC presets (section 12), the teleport pads of the Arcane Sanctuary, and the towns of Acts 2, 4 and 5 in a run. The frame-feed docs were not needed for the argument and were not read.
