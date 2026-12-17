# P1b: one injected time source and the stepping source (2026-12-17)

> status: current. Card sr-p1b-clock (TASK-74970). Plan: `docs/research/scenario-runner-build-plan.md` section 4 P1b. Fork work only; no patch text is in this repo (GPL). Tags: V = seen in this run, S = secondary, U = not verified.

## Result

Done on the fork branch `scenario-runner`, pushed to the private remote the same day. Kill checks K1 and K2 not triggered (below). Nothing was written to the deployed binary, the data dir or the arm X run dirs; no process was killed.

## Fork commit (on the private remote)

| Item | Value |
|---|---|
| Remote | the private d2d fork remote (its remote name is kept out of the repo); never a public remote |
| Pushed sha | `906522c319ddd09e9cb61ab63d926153bc3755fd` on `scenario-runner` (parent `0d3e596ed`, the P0 tip) |
| Proof | `git ls-remote <private remote> scenario-runner` printed `906522c319ddd09e9cb61ab63d926153bc3755fd refs/heads/scenario-runner` (V, run after the push) |
| Files | `apps/d2d/time_source.hpp` (new, 52 lines, no SDL), `apps/d2d/lockstep.cpp`, `lockstep.hpp`, `apps/d2d/main.cpp` (3 lines), `tests/game/test_sr_p1b_stepping.cpp` (new) |
| Worktree | `sr-work/p0`; build dir `sr-work/p0-build` (incremental) |

## What changed (V by reading and diff)

- `time_source.hpp`: two pure sources. `RealSource` is today's arithmetic (wall delta times scale, fractions carried). `SteppingSource` moves game time by exactly one tick (40 ms) per requested frame and by nothing otherwise.
- `lockstep.cpp` `advance()` now delegates to them. In lockstep an unrequested pass through the loop no longer counts as a frame and no longer moves the clock (before: it incremented `frames`). So `frame == tick` over any stepped interval.
- `main.cpp`: the frame-clock read is `d2d::lockstep::advance()`, which reads `clock().wall`, a hook installed once next to `register_verbs` (`SDL_GetTicks() - start_ticks`, the value the old line computed). The default (no lockstep) path is the old arithmetic unchanged.
- The loop still wakes on idle passes to poll the socket and the window (`channel.wait(5)`); what is gone is their effect on the clock and the frame counter. Skipping the draw/update of an idle pass entirely was not done (U whether it matters: an idle pass runs `session.update` with an unchanged `now_ms`, so no tick runs).
- Builds waited in id order: nothing to change. `GameData` builder jobs are a `std::map<int, ...>` (`level.hpp:389`), `poll_levels` walks it in id order and installs each under `wait_for_level_builds`, which the `lockstep on` verb and `--lockstep` already set (`lockstep.cpp`, `main.cpp:2313`). V by reading. The new test sets the flag and crosses three levels.
- `lockstep.cpp` shrinks only partly: the arithmetic moved out (about 15 lines fewer in `advance`), the verbs stay. Not claimed beyond that.

## Tests (all V, same host, `nice -n 19`, host load average 16 to 22)

| What | Command | Result |
|---|---|---|
| Build | `cmake` reconfigure, then `ninja -C sr-work/p0-build -j4 test_sr_p1b_stepping test_world_determinism d2d` through `tools/agentrun.sh d2-srp1b --ttl 3600` | rc 0, 65 s wall (incremental; the P0 full build took 41 min) |
| World-tier determinism (existing) | `./tests/test_world_determinism` (`D2_MPQ_DIR` = the fork tests' data dir) | `world determinism: ok, 750 ticks alike` |
| New stepping test | `./tests/test_sr_p1b_stepping` | `clock seam: ok` then `stepping determinism: ok, 1000 ticks alike, 34 monsters at most`, 3.2 s |
| Full ctest | `p1b-ctest.sh` (`ctest -j3 --timeout 900`), see "ctest" below | see below |

The new test: part A checks the seam alone (default source follows the wall clock and the scale; stepping gives 25 requested frames as 25 ticks with the wall clock running backwards; 50 idle passes give no frame; the injected `wall` hook is read). Part B runs a world for 1000 ticks with level changes at ticks 250, 500, 750 (Cold Plains, Stony Field, Blood Moor) whose only clock is the stepping source, `wait_for_level_builds` on, twice in one process with the heap shifted, the clock origin different (60 ticks vs 123457 ticks) and a different wall noise: every tick's hash alike. It throws if `frame != tick` at the end or if an idle pass moves the clock.

## Hash streams: 5 parallel processes (V)

`test_sr_p1b_stepping <seed>` prints `tick hash16 monsters players`. Five processes at once at seed 4660 plus one at seed 4661, 1000 ticks each, four level changes in the run (start Blood Moor, three hops), `tools/agentrun.sh d2-srp1b --ttl 600 -- p1b-run5.sh`, 5.4 s wall:

| Stream | sha256 of the 1000 lines |
|---|---|
| seed 4660, processes 1 to 5 | all five `63ac775d51c2d22b31da4a7ac5be452d5aaf222fa14f9b10886bad54ad96453c` (`cmp` equal) |
| seed 4661 (negative control) | `34894568ef55c1de6f8832cff3a2d750d300279702b95ed5bb0ce8679100624c` (differs from line 1) |

The seed-4660 digest equals the P1a upstream-ref digest (`docs/probes/sr-p1a-kill-test-2026-12-17.md`), so replacing the hand-stepped clock with the stepping source changed no hash (V). Not shown: why the P1a LINE-ref digest differs from this (U; it was a different ref).

## Session tier: kill checks K1 and K2 (V, with limits)

The session tier is the real `d2d --headless --lockstep` main loop with its client timers, menus, the real `update.cpp` path, the devctl socket and a wall clock (SDL dummy drivers), not the world tier alone. `sr-work/p1b-session.py` starts it (`--seed 3`, class 4, ingame, `--lab-verbs`), then `step 25` sixteen times with `debug goto` at 100, 200, 300 ticks (levels 2, 3, 4), and after each chunk hashes `dump player stats items`, `monsters` and `debug level` together with the step reply. Five sessions at once, 7.2 s wall:

- All five outputs `sha256 316265883b556a0f2897e0517c280c1420fa2073b953878512c4b3a39adccafe`, 16 checkpoints each, equal line by line (V). A session at `--seed 5`: `dcd93072b7cca6a4f8d037587678181a51b7abf5efa0683134c2624ed7a8ab9c` (differs; negative control).
- Every step reply had `frame` equal to `tick` (25, 50, ... 400) (V).
- **K1 (cross-process determinism): not triggered.** World tier 5 of 5 equal, session tier 5 of 5 equal.
- **K2 (a second time seam): not triggered at this depth.** With the real session timers in the loop the engine stayed deterministic across processes and level changes. Limits: the digest is a text dump (player, stats, items, monsters, level), not the engine hash (that is P3); the hero stands still in the first chunks (digest constant until the level change); no pad or touch hold timers (headless uses none), no screenshot-spacing timer was exercised (U); 400 ticks only. A held-input timer reaching a command stays the open case from plan section 3 item 5.

## Existing lockstep behaviour and the Go client

- The unchanged Go client was run against the new binary: a temporary test in `internal/d2dctl` (not committed; it only uses `Dial`, `Clock`, `Step`) started `d2d --headless ... --lab-verbs`, sent `lockstep on`, then `Clock`, `Step(100)`, `Clock`. Result: before `frame=31 tick=41 game_ms=1662`, after `frame=131 tick=141 game_ms=5662`; one second later `frame=131 tick=141 stepped=100` (idle passes counted nothing). Delta frame 100, tick 100, 4000 ms (V). `go test -p 1 -run TestP1bBinary ./internal/d2dctl` passed.
- Behaviour change to know: in lockstep `frame` no longer counts idle passes (it equals `tick` plus the frames before `lockstep on`). Nothing else in the fork reads `Clock::frames` except `devctl_dump.hpp:75` (it prints it) (V grep). A Go caller that waited on the old, noisier counter would see it move less: none is known (U for every caller).
- Existing python lockstep tests: see the ctest section.

## ctest

`ctest -j3 --timeout 900` over the whole fork build (`sr-work/p1b-ctest.sh`, 635 s, host load average 24 to 33): 973 tests, 970 pass or skip, 3 failed: `test_mpq`, `item_create_identified_d2d`, `coop_d2d` (V). All three also failed in the P0 run on the merged tip before this change (`p0-ctest.out`, 972 tests, 5 failed; the two pad tests that failed then passed now, which suggests they are flaky; not investigated, U). So P1b adds no failing test (V). The lockstep users `input_verbs_d2d`, `smoke_d2d`, `paygold_d2d`, `quests_act1`, `quests_act2`, `quests_act4`, `stepverbs`-style python tests passed (V, ctest names above; the full list is in `p1b-ctest.out`). The default (non-lockstep) source was exercised by every non-lockstep python session in that run and by part A of the new test (U for a windowed run: no window was opened).

## What is left

- P2 and later per the plan; the hash stays the upstream test's FNV state hash until P3.
- A session-tier test that holds a key or the pad across a step (plan section 3 item 5) is not written.
- The branch `scenario-runner` carries the P0 merge plus this commit; it is not merged into the deployed line (`didle/line-20261209` was not touched).
