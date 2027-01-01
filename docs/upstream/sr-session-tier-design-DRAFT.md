# Whole-session tier for the scenario runner: design note (DRAFT, nothing posted)

> status: draft for the owner. Read-only inputs: upstream `psi29a/d2decomped` main `tests/runner/` and `apps/d2d/` (read through the GitHub contents API on 2027-01-02), and the private fork proof branches (`scenario-runner` 5051ddd36, `sr-sessiontick` 63100bb9e, `sr-r3-levels` b7887427d; read with `git show`, no edits). Nothing here is posted upstream. Tags: V = checked in the named source this session, S = read in a record and not re-checked, U = unverified or my proposal.

## 1. What upstream has and what it lacks (V, source named)

- `tests/runner/world_session.hpp`: `WorldSession` builds `GameData` and a `World` from a `Scenario`, ticks with fixed times (`origin_ms + (tick+1) * kTickMs`), holds the seal (`apply_setup` throws `SealedError` after tick 0), and exposes `state_hash()` and `take_events()`. Its header says the seal is on `apply_setup` only and `world()` stays mutable.
- `tests/runner/driver.hpp`: `Driver::orders(tick, ReadView, out)` then tick then `observe(tick, events, checkpoint)`; `drive(WorldSession&, Driver&, max_ticks, checkpoint_every)`. The directory has no socket, thread, clock or SDL (his `test_runner_includes`).
- `tests/runner/scenario.hpp` says there is no file format: a test builds a `Scenario` in C++.
- No class called `GameSession` exists (grep of `tests/runner/`; his plan text says the runner "owns a GameSession and its tick").
- The app already has, on upstream main: `--headless` and `--frame-clock stepping` (`apps/d2d/frame_clock.hpp`, `SteppingClock`, one 40 ms tick per frame; #1239), a `screenshot <path>` devctl verb writing into a `screenshots` directory under the user dir (`apps/d2d/main.cpp` lines near 744 and 1124), and devctl verbs `click rclick key pad text move touch wheel menu state cmd debug` (`apps/d2d/devctl/verbs.hpp`). So input and screenshots exist over the socket; what is missing is the socket-free route and a seam that a test can own.

## 2. What the fork has (V, `git show 5051ddd36:<path>`)

| Fork piece | Where | What it does |
|---|---|---|
| `AppSession` | `apps/d2d/scenario_app.{hpp,cpp}` (115 lines) | Wraps ONE frame of the real app loop. `before_frame(in_game)` applies the start level and the setup ops once, asks the driver for the next tick's orders and feeds them to the client session's order queue; `after_frame()` counts ticks, drains event lines, takes checkpoints and lets the driver observe. |
| `--scenario FILE` | `apps/d2d/main.cpp`, doc `docs/scenario-runner.md` ("The session tier") | Implies `--headless --lockstep --no-save`; without a devctl socket the script asks for every frame and prints `H`, `events`, `done` lines. |
| Socket adapter | `apps/d2d/scenario_devctl.cpp` (57 lines) | Fork-only `DevctlDriver`: today's `step n` asks for frames; adds verbs `hash`, `events [since n]`, and (only with a scenario) `scenario-setup <json op>`. |
| Lockstep | `apps/d2d/lockstep.{hpp,cpp}`, `time_source.hpp` | Virtual clock, `step n`, `lockstep on|off`. Upstream's counterpart is `FrameClock` / `SteppingClock`. |
| World-tier twin | `components/scenario/{session,driver,setup,statehash}.*` | Equivalent of what #1245 and #1309 put upstream; fork `Driver` also has `ScriptDriver` and `PolicyDriver`. |

## 3. Mapping onto his `WorldSession` / `Driver` (U for the shape, V for the pieces)

The Driver interface is already the right seam: the fork's `Driver` and his are line-for-line the same three calls (V, both headers). The session tier needs a second session class with the same surface as `WorldSession`, not a second Driver.

Proposed name, from his plan text: `GameSession` in `tests/runner/game_session.{hpp,cpp}`.

| `WorldSession` surface | `GameSession` (fork `AppSession`) |
|---|---|
| `apply_setup(op)`, sealed at tick 0 | same function, same `SealedError`, same 8 ops through `detail::apply_setup_op` on `client session.world` |
| `step(orders)` | `step(orders)`: queues orders through the client's own order path (`order_as`), runs exactly one stepped frame of the real loop, checks the World advanced by one 40 ms tick |
| `state_hash()` | `game::hash_state` over the client's World |
| `take_events()` | event lines, see section 6 (the client's own event queue is the open question) |
| built from `Scenario` + data dir | the same, but it owns an app instance that is not window-bound: headless video, stepping clock, no save, no devctl socket |

`drive(session, driver, ...)` should be templated or take an abstract `Session` so one loop serves both tiers (U; smallest is a pure virtual base with `apply_setup`, `step`, `state_hash`, `take_events`, `tick`, `sealed`).

Two rules from the fork that carry over (V, `docs/scenario-runner.md` of the fork): (a) the client's World clock starts one frame late (first frame of a game only sets `world_ms`), so the session must prime one frame, set the run origin to where the World is after it, and then assert one tick per frame on the 40 ms grid (the fork's K2 check); (b) the K2 throw must apply only to a scenario run, because a plain lockstep app legitimately runs ahead (fork `sr-sessiontick` 63100bb9e fixed that; test `tests/sr_sessiontick_d2d.py`).

## 4. Slices (each one claim, each a PR, each with its own proof; U for sizes)

- srsession1, the headless app seam. Make the main loop callable one frame at a time from a test: extract the loop body of `apps/d2d/main.cpp` into a `frame(now_ms)` the stepping clock can drive, with no wall read, no socket and no window. Claim: a test can run N frames of the real app and get N World ticks. Tests: frame count equals tick count; first-frame priming; plain run unchanged (same `frame_clock` tests). Risk: `main.cpp` is large and shared, so the diff must be a move, not a rewrite. He decides how the loop is split; this is the slice to ask him about first.
- srsession2, `GameSession` + abstract `Session` + `drive` over both. Claim: `test_runner_twice`'s shape runs on the session tier and the hash stream is stable across two runs in one process and five processes. Needs the data directory (skip when absent, as his tests do).
- srsession3, setup and observe on the session tier. The 8 setup ops through the existing `apply_setup_op`, sealed at tick 0, plus `take_events`, plus the hash agreement test of section 6. Claim: the seal holds on the session tier and the refusal count is reported.
- srinput (after 2): key, click and pad as `Driver` orders, section 5.
- srshot (after 2): screenshots to a fixed folder, section 5.
- srlevel (after 3): mid-run level change, section 7.
- srjson (optional, last): the scenario file, section 8.

## 5. Input and screenshots (U)

- Input. Commands stay the rules-level input (`PlayerOrder`, V). For input and UI tests add a second order kind next to it: `InputOrder { key(name, down), click(x, y, button), pad(index, button or axis, value) }`. The Driver returns them from the same `orders` call; `GameSession::step` turns them into the SDL events the frame would have polled. The fork proves the verbs exist as socket code (`key` pushes SDL key down and up events, `pad` uses SDL virtual joysticks, `click` a mouse event; V, `apps/d2d/devctl/verbs.hpp`), and upstream has the same verbs (V). The move is to extract the event building from the verb lambdas into functions the session can call, then have the verbs call those too, so there is one implementation. Caution (S, Fable review in the program status): pad and touch hold timers are read from the wall by the app; a stepped frame must feed them the stepping clock before input tests can claim determinism. Until then input scenarios are not held to the hash bar.
- Screenshots. His plan says "to a fixed folder". Proposal: `GameSession::screenshot(name)` writes `<folder>/<name>.png`, with the folder given in `SessionConfig` (default under the test's temp dir), reusing `screenshot::save_png` that the `screenshot` verb already calls (V). File names by tick (`t000123.png`) so a run's frames sort. Screenshots are output only and must not enter the hash; a test checks that taking one changes no hash (V target: the fork does not do this today, a grep of `components/scenario`, `tools/scenario-run` and `apps/d2d/scenario_*` found no "screenshot"; V).

## 6. Hash mismatch between the tiers (found in fork T5)

What was seen (S, program status table T5): the same scenario file run on the world tier and the session tier gives different hashes, and the session log has 42 event lines against 51. Both tiers were internally stable (five runs equal).

Causes, in order of how sure I am:
1. Hero items. The world tier builds the new hero's starting items with seed 0; the app rolls them with the client's seeds (S, fork note `sr-p3b-hashfix`). The hashed inventory differs from tick 0. U as the only cause: no run isolated it.
2. Hero construction. The fork session tier refuses `hero.seed` because the app makes its hero with the client's own seed (V, fork doc). The world tier takes it. So "same file" is not the same hero.
3. Event lines. The fork's session tier does not drain the players' own event queue because the client reads it inside `update` and draining would change play (V, fork doc). That alone explains fewer lines (42 against 51) but not the hash difference. U for the exact split.

Proposal: do not fix it by editing the engine. Make the agreement a test with a stated scope (srsession3): both tiers built from one `Scenario` must agree on the hash of tick 0 after setup, and on the hash stream for N ticks with a scenario whose hero has no rolled items; where they differ the test names the field (use the hash's per-section output). Decide with him whether the world tier should roll items the way the app does (then `WorldSession` changes) or the session tier should use the scenario's seed (then the app's new-hero path takes a seed). Until he chooses, the doc and tests say "two tiers, two hashes, each stable against itself".

## 7. Mid-run level change (U)

Fact (V, `WorldSession` header and pr4 notes): setup ops, including `goto`, are sealed at tick 0, and #1309 has no level change inside a run. His own `test_world_determinism_procs` (#1238) changes level by calling the World directly (S).

Options:
A. A real in-game route as a command: stairs, portal or waypoint as `game::Command`s, so a scenario takes the same path a player takes. Best for fidelity; needs the command to exist in the game layer (the fork's `cmd waypoint <npc> <level>` verb suggests it does; S, U whether it is a `Command`).
B. Scheduled setup: the `Scenario` carries `(tick, SetupOp)` pairs; the session applies them itself before that tick, records a `setup` line in the event log and keeps the seal meaning "a caller cannot apply setup after tick 0". Smaller, and it is what level-change runs need today. The schedule is data in the scenario value, so the scenario still fully describes the run.
Recommendation: B first (one slice, testable by hash stream), A as the fidelity follow-up. Both need the event log to carry the change so two runs compare it.

## 8. JSON file question

The fork has a reader for `d2d.scenario/1` (`components/scenario/json.*`, fork only). His header says a test builds a `Scenario` in C++ and his plan says scenarios are C++ tests first. Proposal: do not offer the file now. Offer it once, in one sentence, after the session tier lands and only as "if you want files after your language binding, we have a reader": the session tier slices do not depend on it. This follows his stated order; it is not a request.

## 9. Program constraints

- The seal and the no-socket rule must keep holding: the test-support code stays under `tests/` (V, his header: the d2d target cannot link it). `GameSession` needs app code factored into a library that a test links, which is the part he must agree to (srsession1).
- Screenshots and input change nothing in the game; `scenario-run` and the bot-facing socket stay as they are in the fork.
- SR PRs do not count against the fidelity cap; proposal of at most three open at once.

## 10. Text for the owner to approve (issue or discussion; not posted)

Title: Scenario runner: whole-session tier (GameSession), input and screenshots. Design questions before any code

Body:

> The world tier of the scenario runner (`tests/runner/`, thanks for merging it) covers the rules side: the same scenario twice gives the same event lines and state hash. The plan also says the runner "owns a GameSession and its tick", and has input (key, click, pad) and screenshots to a fixed folder. Those are not there yet. Before writing any code I would like your view on the shape.
>
> What I would propose, in slices that each stand alone:
> 1. A way to run the real app loop one frame at a time from a test (headless, stepping clock, no socket, no window), as a move of the loop body, not a rewrite. This is the part that touches `main.cpp`, so I would like to know how you want it split.
> 2. `GameSession` next to `WorldSession`, behind one small session interface so `drive()` works for both. Same seal, same setup operations.
> 3. Setup and observe on that session, plus a test that the two tiers agree on the tick-0 hash for one scenario. I have seen the two tiers give different hashes for the same scenario; my guess is starting items (rolled by the app, seed 0 in the world tier) and I would like to know which side you want to change.
> 4. Input as a second kind of order (key, click, pad), built from the same event code the `key`, `click` and `pad` devctl verbs use, so there is one implementation.
> 5. Screenshots written to one folder per session, named by tick, never part of the hash.
> 6. A level change inside a run. Setup operations are sealed at tick 0, so `goto` cannot be used after it. I see two ways: a command a player could issue (stairs, portal, waypoint), or a scheduled setup step that is part of the `Scenario` value and is written to the event log. I prefer the second first and the first later; which do you want?
>
> On scenario files: I have a small JSON reader for a `Scenario`, but I know you want C++ tests first, so I am not proposing it now.
>
> Each slice would be its own PR with its own tests. Would you like this as an issue, a discussion, or go straight to a PR for slice 1? I will not start on anything that touches the main loop until you have answered.

The body names no fork, bot or internal card. His CONTRIBUTING.md welcomes agent-assisted contributions and points to AGENTS.md (V, read this session); check AGENTS.md for an attribution rule before posting (U, not read).

## 11. What I could not verify

- Whether a level-change `Command` exists in the game layer (U, section 7A).
- The T5 mismatch cause (section 6, U): no run isolated it.
- Whether main's loop can be split cleanly for srsession1 (U; reading `main.cpp` in full was out of scope).
- No build or test run: docs-only card.
