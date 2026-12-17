# sr-p4-driver: scenario runner P4 (Driver, ScriptDriver, PolicyDriver, AppSession, DevctlDriver, `--scenario`, R6 test)

> status: current, 2026-12-17 (card sr-p4-driver, TASK-74973). Plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md) section 2.1 and the P4 row, risks R2 and R6, kill check K2. Previous phases: sr-p1b-clock, sr-p2-loader, sr-p3-hash. Fork code is not in this repo (GPL); this file is the record.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commits (on the private remote)

| Sha | What |
|---|---|
| `c707d1740` | first cut (did not build yet) |
| `5689a1be61f137fcf6842593c15ec83e20c9c126` | Driver, ScriptDriver, PolicyDriver, setup operations split out, AppSession, `--scenario`, verbs, R6 test |
| `b86553701bab61a653283d397858fd86d7812b74` | `goto` at a cell, debug trace removed, the session tier in the fork's `docs/scenario-runner.md` |

Branch `scenario-runner` on the private d2d fork remote (never a public one; `git remote -v` checked before each push). Proof (V): after the last push `git ls-remote <private remote> scenario-runner` printed `b86553701bab61a653283d397858fd86d7812b74 refs/heads/scenario-runner` (after the middle push: `5689a1be6...`). Parent of the series: P3 tip `db7b4c811`. Nothing written to the deployed binary directory, the data directory, the arm X run directories or the line branch; no process killed; builds and tests at `nice -n 19`.

## What was built (V by build and test)

- `components/scenario/driver.{hpp,cpp}`: `Driver` (called in this order per tick: `orders(tick, read access)`, the runner ticks, `observe(tick, events, checkpoint)`), `ReadView` (const World and GameData), `ScriptDriver` (the file's commands at their ticks), `PolicyDriver` (a C++ function of the state), `drive()` (the world-tier loop over any driver; `run()` is now a `ScriptDriver` over it). `setup.{hpp,cpp}`: the setup operations as functions over a World and GameData, shared by both tiers (no behaviour change in the world tier: the P3 five-process digests are unchanged, below). `EventLog` takes a flag to leave the players' own event queue alone.
- `apps/d2d/scenario_app.{hpp,cpp}` (`AppSession`: one frame of the headless app loop on top of the P1b stepping source; hooks in `main.cpp`: one call before the clock read, one after the frame, one construction, one verb registration); `apps/d2d/scenario_devctl.cpp` (the fork-only `DevctlDriver` side: verbs `hash`, `events [since N]`, and with a scenario `scenario-setup <json op>`); `--scenario FILE` and `--scenario-events FILE` in `options.cpp` (implies `--headless --lockstep --no-save`; seed, class, name, mode from the file).
- Setup `goto` takes an optional cell (`x`, `y`): needed to stand the hero a few cells from a warp.
- The wire is unchanged: `step`, `clock`, input and item verbs as before. The old `scenario_not_in_d2d` ctest is retired (the app now links the library); R6 is tested on reachability instead.

## Findings (V)

1. **The client's world clock starts one frame late.** `session/walk.cpp` sets `world_ms` on the first frame of a game and ticks nothing that frame. P1b's `frame == tick` holds for the clock verbs; the World itself has one tick fewer: after `step 3` the hash says `tick=2` and `clock` says `tick=3`. `AppSession` counts the World's own ticks (`world.now`), puts the run's start at the end of the priming frame, and checks that each later frame ticks exactly once on the 40 ms grid (it throws otherwise). This is a fixed one-frame offset at game start, not a second wall-clock read: **K2 not triggered** (no second time seam found; the same arithmetic held across three level changes in five processes).
2. **A `move` is a held button.** The World treats a `move` as the mouse button held: a hero keeps walking only if a `move` arrives every tick (the scenario file repeats it; `fresh` true on the first, false after). A one-shot `move` walks a few cells at most.
3. **The players' own `events` are the client's queue** and the client reads them inside `update`, so the session tier cannot log them without changing play. Its event log is the combat journal and the derived births, deaths and drops. The world tier logs all of it. Gap (U): level changes show only through the hash and `debug level`, not as event lines in this tier.
4. **Session hash does not equal the world-tier hash** for the same scenario (seed 3, class 4, start level 2, 20 ticks, no commands): world `4d890994ffb4f0a4` / `ea97e0010ec75278` at ticks 10 / 20, session `7d9a83ca3d451635` / `197d9e8de32b8251` (V, `scenario-run` against `d2d --scenario`). Cause not isolated (U): candidates are the hero (the app makes it with the client's own rng), arrival position and time origin. So the AC's fallback holds: the proof is session against session.

## Tests (all V, same host, `nice -n 19`)

| What | Result |
|---|---|
| Build: `ninja -j4 d2d test_sr_p2_runner test_sr_p3_statehash scenario-run` (through `tools/agentrun.sh d2-srp4`) | rc 0 |
| `ctest -R "sr_p\|scenario\|test_world_determinism\|lab_verbs_d2d\|smoke_d2d"` | 9 of 9 pass: `test_sr_p1b_stepping`, `test_sr_p2_json`, `test_sr_p2_includes`, `test_sr_p2_runner`, `test_sr_p3_statehash`, `test_world_determinism`, `smoke_d2d` (141 s), `sr_p4_scenario_d2d` (27 s), `lab_verbs_d2d` |
| World tier unchanged by the refactor: `p3-run5.sh` (five parallel `scenario-run`, the P3 `multi` scenario) | all five stream digests `0af317871f929492...`, event digests `310eca9358ccc45c...`: the same two values as in the sr-p3-hash record |
| `sr_p4_scenario_d2d.py` (new, ctest name `sr_p4_scenario_d2d`) | 1. `apply_setup_op` referenced from `scenario_app.cpp` only. 2. Plain app: `scenario-setup` answers `err ... unknown verb`; `hash` and `events` answer. 3. Scenario app with a socket: `scenario-setup` ok before the first tick (the hash moves), refused with "sealed" after `step 3`. 4. Two runs of one scenario give identical output; another map seed differs |
| Unchanged Go client against the new binary: a temporary test in `internal/d2dctl` (`Dial`, `Do("lockstep on")`, `Clock`, `Step(100)`, `Clock`, then `hash`, `events since 0`; not committed) | before `frame=0 tick=0 ms=0`, after `Step(100)` `frame=100 tick=100 ms=4000`, a second `Clock` the same; `hash` twice equal (`tick=99`); 19 event lines. `go test -p 1 -run TestP4Binary ./internal/d2dctl` passed |

## The proof: five processes, session tier, three level changes (V)

Scenario `session3.json` (seed 3, hero class 4, start Blood Moor, setup `goto` (2, cell 68,29), `set_level` 9, `spawn` zombie1 x2; 260 ticks, checkpoint every 20; `move` every tick: to the cave mouth cell (66,28) ticks 0 to 59, to the Den's exit cell (8,28) ticks 60 to 139, to (66,28) again from 140). Level per 20-tick chunk read over the socket in a separate run of the same file (`debug level`): `2 2 8 8 8 2 2 2 8 8 8 8 8 8`, so Blood Moor, Den of Evil, Blood Moor, Den of Evil: three level changes (V). `p4-run5.sh`: five parallel `d2d --scenario` processes, each its own HOME, run twice (first build, then the final binary):

| Scenario | sha256 of the five `H`/`events`/`done` outputs | sha256 of the five `--scenario-events` files | Notes |
|---|---|---|---|
| `session3.json` (seed 3) | all five `839ac79a0a52bf0baa83518d77579ca66d5eca6ca8990351d6b55f42f2a0dda8` | all five `c645f8b6f1e7c5496cf150fac217e1afb96022be9c3143bf4e60e4003784d3d7` (19 lines) | 13 checkpoint lines, 13 distinct hashes |
| `session4.json` (same file, map seed 4) | all five `2866bed8813abc95045ec3175897a0036dca431b9518d20f0f1f3c62a6ce1573` | all five `d6d4ac21d306aa09ed8a665f2f958d20a3af0bef46f0e5c6543ac182d66a8406` (10 lines) | differs from seed 3 at every checkpoint (negative control) |

Limits (U): one host, one binary, cross-host identity not claimed; 260 ticks; the hero does not fight in the checkpoints; a held pad or touch timer is not exercised (headless uses none); the hash gap list of the sr-p3-hash record (and the Opus completeness review it names) is unchanged by P4.

## R2 and R6

- R2: no field was added to the exclusion list (the list is in the fork's `docs/scenario-runner.md`). Five processes agreeing at every checkpoint in the session tier shows no presentation state leaks into the hash in these runs (V for them).
- R6: tested (table above). The runner library is linked by the app now, so the guard is reachability: setup operations only from `scenario_app.cpp`, only with `--scenario`, only before the first tick.

## Left

- A level-change event line in the session tier (needs a tap before the client takes the World's events).
- Why the session and the world-tier hashes differ (which section: needs the section digests in the `H` line of the app, or a test that prints them).
- `DevctlDriver` is a verb set over today's socket pump, not a `Driver` subclass that blocks inside `orders`: the loop of the app is the pump. Equivalent for determinism (the clock cannot move while the socket waits), not the shape of plan 2.1 (I).
- `PolicyDriver` exists and is exercised only as a type (no test drives a policy yet).
