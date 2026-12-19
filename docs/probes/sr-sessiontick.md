# sr-sessiontick: no K2 throw without a scenario; T5 through the socket

> status: current, 2026-12-19 (card srsessiontick, TASK-75115). Fixes review finding F8 of [fable-review-scenariorunner-2026-12-19.md](fable-review-scenariorunner-2026-12-19.md) and repeats T5 of [sr-p5-proof.md](sr-p5-proof.md) through the devctl socket. Fork code is not in this repo (GPL); this file is the record. Headless d2d on the worker host, nice 19, at most two d2d at once, no game, no window.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commit (private remote only)

Branch `sr-sessiontick` on the private d2d fork remote, one commit on top of `scenario-runner` tip `5051ddd36` (the P5 build). V: `git ls-remote` of the private remote printed `63100bb9e176bb60181731aa6f7a89c3f96d69ae refs/heads/sr-sessiontick` after the push. `scenario-runner` itself and every other branch untouched.

| Sha | What |
|---|---|
| `63100bb9e176bb60181731aa6f7a89c3f96d69ae` | `apps/d2d/scenario_app.cpp`: the "N ticks ran in one frame" throw (K2) now applies only to a scenario run; a plain run follows the World's count (`tick_ = ran - 1` when more than one tick ran). New test `tests/sr_sessiontick_d2d.py` (registered in `tests/CMakeLists.txt`) |

## What F8 claimed, and what is true (V)

`AppSession` seals on the first stepped frame with or without a scenario (`before_frame`), so a plain bot-driven lockstep process also runs `after_frame`'s checks. The 40 ms grid check is already guarded by `scenario_`; the "ticks ran in one frame" throw was not.

1. Game menu pause: NOT a way to reach it on the P5 build (V). The reach test opens the game menu with `key Escape` under `--lockstep`, steps 12 frames (hash tick stays 4), closes it and steps on: the process survives on the unfixed build, tick 4 to 4 (menu) to 17. Six more open/close sequences (Escape twice in one batch, adjacent open/close, 20 cycles, big steps, close inside a 40-frame step) also never threw. Reason (S, read): `rules::GameClock::advance` does not advance the game time while the menu is open and `walk.cpp` skips the tick loop for the frame the menu opens, so the World lags by exactly the frame that closes it and runs one tick. The reach test keeps that as a regression guard.
2. `lockstep off`, real time, `lockstep on`, `step` (V): the World ticks on its own while off, the next stepped frame sees many ticks. On the unfixed binary (`p5-build`, sha256 `f9178f4806ec689f3a613ffc1f31466590623690d3938fb65254a2b0ca3f4162`) the process ends: `d2d: scenario: 27 ticks ran in one frame (a second time seam; K2)`, and the test fails with "step after lockstep on did not answer". This is the reachable form of F8 without a menu. U: a new game started in the same process (the elapsed time counts from a stale `t0_`) would take the same path; no devctl verb starts one, so it was not run. With the fix the count jumps to the World's tick and the run goes on (hash tick 4 to 44 in the test).

## Fix and checks (V)

Build: `cmake -S . -B sessiontick-build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, `ninja -j4 d2d` through `tools/agentrun.sh`, nice 19, rc 0, 494 s. `d2d` sha256 `b8da0d252ea3b5000762cd1599025fd9ab9f3937998ab08498f4a66f4f95c694`.

- `sr_sessiontick_d2d.py <d2d>`: fails on the P5 build (part 2), passes on the fixed build (both parts).
- `sr_p4_scenario_d2d.py <d2d> apps/d2d` on the fixed build: ok (setup refused after the first tick, two runs identical, another seed differs). The K2 check for scenario runs is unchanged.

## T5 through the socket (V)

Scenarios `p5a.json` (sha256 `a5c362d7...`) and `p5b.json` (`cf2f943e...`) of sr-p5-proof, 3300 ticks, `checkpoint_every` 25. Five runs each on the fixed build, each its own home, the scenario with a socket (`d2d --no-save --data D --scenario F --headless --devctl SOCK`, no auto-run): `lockstep on`, `step 1` (the priming frame ticks nothing), then `step 25` and `hash` 132 times, then `events`; two at a time (the day's rule), nice 19. The `hash` verb has no monster count, so the compared H line is `H tick fnv sha256 rounded`.

| File | five socket runs: H stream | five socket runs: events | the five auto-run runs (same binary, no socket) | the five recorded T5 runs of sr-p5-proof |
|---|---|---|---|---|
| p5a | all five sha256 `369b54801900bb17...` (132 lines) | all five `21790d75b9066c94...` (42 lines) | each run equal line for line (H without the monster count, events byte equal), rc 0 x5 | equal to the five recorded runs |
| p5b | all five `a3e8c105d841ae75...` (132 lines) | all five `3f49ae9367f64220...` (68 lines) | same, rc 0 x5 | same |

So the socket-stepped session tier gives the same hashes and events as the auto-run path, and the fix changed neither (the auto-run H and event files of the fixed binary equal the recorded P5 T5 files, monster count column included). Lab scripts `st-build.sh`, `st-sock5.py`, `st-auto5.sh` and outputs `p5-out/run/s5*` and `a5*` are in the lab work area, not in this repo.

## Limits (U)

One host, one build, one day. The menu case is not a reproduction of F8 as written (item 1); the throw was reached by lockstep off and on. A scenario run with a socket and a game menu keeps the K2 throw by design (a menu is not part of a scenario). The new-game case is not run.
