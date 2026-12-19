# sr-r3-levels: several outdoor levels with live rooms, walk order under ASLR

> status: current, 2026-12-19 (card srr3levels, TASK-75116). Answers Fable review F3 / plan risk R3 (the Fable review `docs/probes/fable-review-scenariorunner-2026-12-19.md`, branch `agent/fbsr` commit `4fcd66832`, not on main when this was written; plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md)). Headless `scenario-run` on the worker host, no game, no window. Fork code is not in this repo (GPL); fork branch `sr-r3-levels` on the fork's private remote, tip `b7887427d51146e3c08c206bfa85c228ca203c2b`, off `scenario-runner` `5051ddd36`.

## Verdict

**No split.** Two scenarios, each with five outdoor Act 1 levels holding live rooms at once, give one state hash per scenario over every run: 20 runs of `r3a` under ASLR and scheduling variants, plus 18 runs that force other walk orders of the pointer-keyed `Spawning::levels` (V, sha256 of the H-line streams below). A second digest of what `relevel` leaves on each level (outside the state hash) is equal too (V). The code read finds no loop whose result depends on the walk order (S). **The six loops were not switched to level-id order**, as the brief says to do when nothing splits and the code shows no real dependence. Acceptance criterion 2 stays open on purpose. Its mutation test exists (`D2D_SR_REHASH`, below), but the fix it would guard was not made.

## 1. Fork commits (V: `git ls-remote` of the private remote printed `b7887427d…` for `sr-r3-levels` after the push)

All are tool-side, in `components/scenario/runner.cpp` and `tools/scenario-run/r3/`. Engine code was not changed, so the state hash and the event log are those of `5051ddd36`.

| Commit | What |
|---|---|
| `b69866b8f` | `D2D_SR_LEVELS=1`: at each checkpoint, a stderr line `L tick n live=id:rooms,... walk=ids`. `live` lists the levels with live rooms, by id. `walk` is the order this process iterates `Spawning::levels` in. Not hashed, not an event |
| `4788090de` | `D2D_SR_RECTS=1`: each level's act rect on the same line |
| `afb5fed51` | **Mutation `D2D_SR_REHASH=N`**: `Spawning::levels.rehash(N)` before every tick. It changes the order the engine's loops walk the map in and nothing else. A hash that moves with N names an order-sensitive walk |
| `8e464d012` | `lay=` digest on the L line: FNV over the levels by id of `lays`, `laid_up`, `tile_walk`, `laid`, `room1_seeds`, `unit_rooms`. This is what `relevel` writes, and the state hash does not cover it directly (S: `statehash.cpp` has none of these fields; it has `repicked` and `seeds_laid`) |
| `919da1c34`, `b7887427d` | `tools/scenario-run/r3/r3gen.py` (writes the scenarios) and `r3-run.sh` (the harness: variants, two processes at a time, nice 19; it takes an absolute scenario path) |

Build: the P5 recipe (`cmake -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, `ninja -j4 scenario-run d2d test_world_determinism test_sr_p3_statehash`, nice 19, through `tools/agentrun.sh`), rc 0, 498 s, then incremental for the runner. The final `scenario-run` sha256 is `9efb65276747b49397770d4d5f20edd0f8b5fe868d4ab201954388463c8b2044` (at `8e464d012`; the 20 runs in section 3 used the build at `afb5fed51`, which differs only in the stderr line).

## 2. Scenarios (V: sha256 of the files)

- `r3a` (`5c136d89…`): map seed 3, Barbarian level 12. Setup `goto` Dark Wood (5), Stony Field (4), Burial Grounds (17), Cold Plains (3), then Blood Moor (2) cell (60,30), 6 `zombie1` and 6 `fallen1`. Then 1,500 ticks with a move every tick between (94,30) and (40,30) in Blood Moor. Checkpoint every 12 ticks, 125 H lines.
- `r3b` (`9fc9791e…`): `r3a` on map seed 4.
- What it exercises (V, L lines): from tick 12 to 132 **five levels hold live rooms** (`live=2:15,3:9,4:9,5:9,17:9`). At the sweep before tick 144 the four left-behind levels release their rooms **in the same sweep** (`live=2:9` from tick 144). So the first loop of `sweep_idle_rooms` retires rooms in four levels in one pass, and the second loop calls `relevel` for each changed level in walk order. The `lay` digest changes there.
- Not reached (V): the walk to Blood Moor's east edge did not bring Cold Plains' rooms up again (no level but 2 is live after tick 144). The many-level window is the setup window, once per run. The Den of Evil (8) entered the map later in the run (in `walk=`) with no live rooms.

## 3. Runs and hashes (V: `r3-run.sh` outputs, sha256 of the H lines, the event file and the L lines without `walk=`)

| Set | Runs | H-line sha256 | Events | `lay` stream | Walk orders seen |
|---|---|---|---|---|---|
| `r3a`, 20 runs: 8 plain, 2 `setarch -R` (ASLR off), 2 `taskset -c 3`, 2 `chrt --idle 0`, `MALLOC_PERTURB_` 165 and 90, 2 `--twice` (heap shifted, clock origin moved, rc 0), 2 with a 3 kB env pad | 20/20 rc 0 | all `2467aaf4be60241e…` | all `b1b8e309…` (the `--twice` runs write none) | not recorded in this set | `3,5,17,4,2` (19), `3,4,5,17,2` (1) |
| `r3a`, mutation `D2D_SR_REHASH` = 1, 2, 3, 5, 7, 11, 13, 64 | 8/8 | all `2467aaf4…` | all `b1b8e309…` | (rerun below) | `2,4,5,17,3`, `2,4,17,5,3`, `3,5,17,4,2` |
| `r3a` with the lay digest: 4 plain, ASLR off, idle, `REHASH` 1, 11, 13, 64 | 10/10 | all `2467aaf4…` | all `b1b8e309…` | all `0a899ace50d065a4` | `3,5,17,4,2`, `2,4,5,17,3`, `2,4,17,5,3`, `3,17,4,5,2` |
| `r3b`: 4 plain, `REHASH` 1, 2, 3, 5, 7, 13 | 10/10 | all `632a03d4166bf3f0…` | all `a4b14ad8…` | (rerun below) | `3,4,17,5,2`, `3,17,4,5,2`, `2,5,17,4,3` |
| `r3b` with the lay digest: 2 plain, ASLR off, `REHASH` 1, 13, 64 | 6/6 | all `632a03d4…` | all `a4b14ad8…` | all `3c9f9e1f3e16d631` | `3,4,17,5,2`, `2,5,17,4,3` |

The walks include orders with Blood Moor first and Cold Plains last, and the reverse, so neighbours were laid in both orders in the release sweep. Natural variation alone is weak: ASLR moved the order in 1 of 20 `r3a` runs and 1 of 4 `r3b` plain runs. The mutation is what covers the orders.

Priorities: all runs at nice 19 (lab rule), varied by `chrt --idle`, pinning and ASLR off. Different nice values as in P5 were not used (U whether that matters; P5 found none).

## 4. The loops (code read at `5051ddd36`)

| Loop | Walk-order dependence |
|---|---|
| `gamedata.cpp:871` (sweep, retire) | none (S): each level ages its own rooms; `room_order` loses elements by value; `changed_levels` is only searched; the returned `released` is thrown away by `tick.cpp:443` |
| `gamedata.cpp:886` (sweep, `relevel`) | none shown (V for these orders by the `lay` digest and the hash; S by code: `relevel(A)` may lay a neighbour again via `lay_again`, but every lay reads `Spawning::LevelState::order`, which the loop does not change, and the comment at `relevel` says a level's re-picks do not depend on its neighbour's picks) |
| `objgroups.cpp:1432` (`refresh_others`) | none for disjoint rects (S): `at()` returns the first other level whose rect holds the cell, and the outdoor rects do not overlap (V for levels 2, 3, 4, 5, 17 at seed 3, `D2D_SR_RECTS`). U for an indoor level whose act rect could overlap another's |
| `world/objects.cpp:797`, `:803`, `:859`, `world/tick.cpp:653` (`doors`, `operated`) | none (S): `std::map` keyed by `(const Level*, int)`, every body filters `key.first == level`, so one level's entries come in `int` order whatever the address order. The `:653` erase is per entry |

## Limits (U)

- One host, one build, one day. Act 1 outdoor levels only. The many-level window is the setup window (about 130 ticks), not a long walk. No socket and no bot (`d2d --scenario` was not run; the engine path is the same, S).
- The `lay` digest is a debug line, not part of the state hash. Adding `tile_walk` and the laid order to the hash is a separate decision.
- The overlap case of `refresh_others` (an indoor level's rect inside another's) was not looked for.
