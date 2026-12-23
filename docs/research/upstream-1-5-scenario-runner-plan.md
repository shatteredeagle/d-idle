# Upstream 1.5 and the scenario runner: mapping, split, PR ladder, advice on #855

> status: current, 2026-12-23 (card upstream15). Design only: docs, nothing built, run, pushed or posted. No GitHub write of any kind was made and no reply to the maintainer is drafted here. Consumer: the decomp lane lead and the owner (open questions, section 5).

Tags: **V** = read this session, file and line named (upstream main `4c5eb09ce`, 2026-12-23, read with `git show` / `git grep` in the fork checkout's upstream remote on the worker host, GET only; a bare `path:line` is on that ref; "PR 855" facts from `gh pr view`, GET). **S** = shown by an existing record of ours (named). **U** = not checked. **I** = inferred, reason given. Nothing in this doc is a game.exe claim.

## 0. Answers in short

- Most of 1.5 is already done on upstream main, by the maintainer. He wrote `docs/design/determinism.md` with the table of every clock read (lines 61-86), added `rules::GameClock` and moved the World's clock onto the session's mapping (`apps/d2d/session/update.cpp:95`, `apps/d2d/session/walk.cpp:529-546`), and added a two-run test (`tests/game/test_world_determinism.cpp`). What 1.5 still lacks on his main is one thing: the frame clock at `apps/d2d/main.cpp:1418` is still `SDL_GetTicks() - start_ticks`, with no way to hand the loop another time source (V). That is the seam #855 puts in, plus the devctl verbs he does not want.
- The epic's five asks mostly exist in our fork (sr-p0..p6, section 1) and are the part of his "Scenario runner" outline that goes beyond 1.5. Only part of them is upstream-shaped: the world-tier runner, the hash and the log. The socket, the lab verbs and the bot's journal stay ours.
- Recommendation on #855: **supersede it with PR 1 of the ladder in the clock-seam shape, do not rebase it** (section 4). Closing #855 is not covered by the standing go; it needs the owner (section 5).

## 1. MAPPING

### 1.1 The epic's five asks against what exists and against his text

His text: `docs/design/modding.md` section 1.4 lines 113-119, 1.5 lines 121-131, "Dev tooling, any time" lines 312-334, open question about #855 at lines 354-356 (V).

| Ask (epic TASK-74968) | What exists (card, record) | His text | Gap or fit |
|---|---|---|---|
| 1. Driver interface, socket only in a fork adapter | P4 built on the fork: `Driver`, `ScriptDriver`, `PolicyDriver`, `AppSession` (TASK-74973, sr-p4-driver.md, S). No `Driver` subclass for the socket yet; the socket-stepped path is T5 of sr-sessiontick (S, Fable review section 2) | "it owns a GameSession and its tick ... no socket, no wall clock" (modding.md:323-326, V) | Fit for the world tier (the runner library has no clock, thread or socket include, checked by a test, S). There is no `GameSession` class upstream: `ClientSession` owns the World (S, plan section 0). The app tier has both a socket and a wall clock; its proof is by running, not by construction (S, Fable review D1) |
| 2. Tick stepping, no wall clock | P1b: one injected time source, a stepping source gives one tick per requested frame (TASK-74970, fork `906522c31`, S). 5 parallel headless lockstep sessions equal (S) | "Every game-visible time comes from the World's tick" (modding.md:122-123, V) | Fit, and this is PR 2 of the ladder. His main has the mapping but not the injection point (V, `main.cpp:1418`) |
| 3. Scenario data file `d2d.scenario/1` | P2 reader, strict, 8 setup operations (TASK-74971, S) | "Scenarios are C++ tests at first" (modding.md:325-326, V). Files wait for the language binding (3.3, `modding.md:302-310`) | Mismatch of shape: he wants C++ tests first. Hold the JSON reader back as a later offer (Fable review D13 and section 2, S) |
| 4. Setup operations, only in the runner, sealed at tick 0 | P2 `rng_seed goto spawn give set_level set_stat set_points quest` plus a seal (S). `merc` and `object` missing, and the lab verbs stayed (S, Fable review section 2) | "Setup operations ... exist only here, never in play. Today's `debug` setters move here" (modding.md:327-329, V) | Fit in intent. His "today's debug setters move" is the opposite of our fork, where the bot still calls the lab verbs |
| 5. Event log and state hash at fixed ticks | P3, P3b: `d2d.statehash/1`, event log, 548 mutation cases, 5 processes equal (TASK-74972, TASK-74991, S). Honest not-covered list in sr-p3b-hashfix.md (S) | 1.4: events "emitted in tick order, so the same run gives the same event log" (modding.md:117-118, V); 1.5 "Done when" (modding.md:128-131, V) | Fit. His own test hashes players, monsters, missiles, ground items and the rng (determinism.md:12-14, V); ours is wider but still has gaps |
| Success test: two runs identical, N=5 parallel identical | P1a on his main: 5 processes, 1,000 ticks, 3 `arrive()` calls, 4 rounds equal (S, sr-p1a-kill-test-2026-12-17.md). P5: T1-T3, T5 green; T4 second day green; T6 green on the fork's main to tick 12252; T7 partial (TASK-74974, S) | "two runs of one scenario ... give the same event log and state hash at fixed ticks" (modding.md:128-131, V) | His own test covers the in-process form (determinism.md:9-26, V). Ours adds processes, level changes, a wider hash. The proof sits on three fork branches never joined (`scenario-runner`, `sr-sessiontick`, `sr-r3-levels`, S) |
| (P6) split into PRs | not started (TASK-74975) | n/a | This doc is that card's input |

Existing pieces on our side that the runner builds on: the lockstep clock (fork `lockstep.{hpp,cpp}`, S, plan 1.2), the state hash and journal (`internal/d2dctl/journal.go`, `tools/d2ddet`, S), the seed of the whole thing in his test.

### 1.2 Every wall-clock read in input, pad and heartbeat code on upstream main

From `git grep -n "SDL_GetTicks\|SDL_GetPerformanceCounter\|steady_clock\|system_clock\|std::time\|GetTickCount\|clock_gettime" upstream/main -- apps components` (V). His own table is `docs/design/determinism.md:61-86` (V); the Decision column is our proposal where it differs from his or adds the scenario-input case. "Tick" means the injected frame source of PR 2, which in a scenario gives the World's tick; "presentation" means the World never sees it.

| # | File:line | What it times | His class (V) | Proposed decision |
|---|---|---|---|---|
| 1 | `apps/d2d/main.cpp:848` `start_ticks` and `:1418` `now_ms = SDL_GetTicks() - start_ticks` | the frame clock every screen draws by; the session ticks the World from it (`update.cpp:95`, `walk.cpp:529`) | game-visible through the session's mapping | **Moves to the tick source** (the one real change; PR 2) |
| 2 | `main.cpp:2279` `std::random_device` | the map seed when `--seed` is absent | game-visible on purpose | Stays; a scenario always sets its seed (setup op) |
| 3 | `main.cpp:524`, `:954-955` `SDL_GetTicksNS` (frame start, `frame_start_ms`) | the frame cap; `frame_start_ms` also feeds `heartbeat_ms` at `:978` and the `dt_input` timing report at `:2134` | presentation | Presentation only. Headless stepping skips pacing (our fork already does, S plan 2.2) |
| 4 | `main.cpp:640` | the title screen before the frame clock starts | presentation | Presentation only |
| 5 | `main.cpp:747` `pad_last_ms`, `:1104-1106` `pad_now`, `pad_dt` | the gamepad cursor's speed (`pad_dt` clamped to 0.1 s) | presentation (input) | Presentation for `Command` scenarios. **Moves to the tick** for key/click/pad scenarios, because `pad_dt` decides where the cursor lands and so which `Command` is sent (I; his scenario outline asks for pad input at `modding.md:330-331`, V) |
| 6 | `apps/d2d/input/gamepad.cpp:120` `refresh(SDL_GetTicks())` | the pads' refresh | presentation (input) | Same as 5: wall in play, injected source in a pad scenario (I) |
| 7 | `main.cpp:920`, `:924-936` watchdog thread, `:978` store | a "MAIN STUCK" stderr report; the thread reads `SDL_GetTicks` and sleeps 250 ms | presentation (diagnostics) | Presentation only; must stay off in the runner's stepping mode or the stepping source stalls look like stalls (I) |
| 8 | `main.cpp:1415`, `:2106`, `:2123` `t_after_*` | the frame's timing report | presentation (diagnostics) | Presentation only |
| 9 | `main.cpp:325` `steady_clock` | at most one crash-frame capture a second | presentation (diagnostics) | Presentation only |
| 10 | `main.cpp:1863` `system_clock` | net log file name | presentation (diagnostics) | Presentation only |
| 11 | `session.hpp:385` `wall_ms`/`wall_last_ms`, set at `update.cpp:92` from the frame's wall time, used by `update.cpp:219,456,629-630,1257-1258`, `touch.cpp:133-1057`, `draw.cpp:432,691`, `touch_*.cpp` | game menu and controls animations, Light Quality, touch and pad hold timers, screenshot spacing | presentation (input); "what must run on regardless reads the wall" (determinism.md:56-58, V) | Same as 5 for the hold timers (`drive_pad_hold`, `drive_touch_hold`, `update.cpp:629-630`): they turn input into commands, so a key/click/pad scenario needs them on the injected source (I). Everything else here: presentation |
| 12 | `apps/d2d/audio/audio.hpp:638,781,815,823` | fades, the music's place | presentation (sound) | Presentation only. Our records show the sound queue and cross-fade values in the dump differ run to run (`sfx=`, `music_old=`, S Fable review section 2); they are outside the World hash, and the bot-side journal masks them |
| 13 | `apps/d2d/render/world_view.cpp:309` `std::time` | the stars' seed, "game.exe mixes time() in" | presentation (client only) | Presentation only |
| 14 | `apps/d2d/netgame.cpp:72-73` `steady_ms`, used at `:112-410` | a joined game's receive deadline, trade settle time, walk and item-traffic spacing | presentation (transport) | Presentation only: no joined game in a scenario (I) |
| 15 | `apps/d2d/session/lan.cpp:44` `steady_ms` | a LAN joiner's save interval | presentation (saves) | Presentation only |
| 16 | `apps/d2proxy/main.cpp:102-133,204` | idle timeout, log name | presentation (transport) | Not part of d2d's loop |
| 17 | `components/game/world/view.cpp:374` `std::time` | the save header's last-played field | not game time | Stays; a scenario that saves must mask that field in any compare (I) |
| 18 | `components/net/lan.cpp:22`, `lan.hpp:118-156`, `net_log.cpp:22`, `components/log/log.cpp:29,48,64` | transport timeouts, log stamps | presentation | Presentation only |
| 19 | `components/userdir/userdir.hpp:154` `std::random_device` (found by our grep, not on his list) | a temp file name for atomic saves | not game-visible | Presentation only; propose adding it to his table (I) |
| 20 | `frontend.cpp:603`, `input/cursor_anim.hpp:46`, `world/commands.cpp:587`, `rules/*` (`shop_action.cpp:38`, `hostile_toggle.hpp:22,35`, `light.hpp:132`, `waypoint_refusal.hpp:10`, `click_spot.hpp:99`, `stars.hpp:26,68`), `net/d2gs/split.hpp:79` | comments naming game.exe's `GetTickCount`; the code takes `now` as an argument | n/a | Not reads. Where the argument comes from is U per file (the rules take a time the session passes; whether it is always the game clock or sometimes `wall_ms` is not traced here) |

Things the grep does not catch and the table does not cover (all I or U): wall-timed level-build threads (the fork's `wait_for_level_builds` switch exists for this, S plan 1.2; upstream has no such switch, S), container order that follows pointers (S plan section 3: only a multi-process test can show), `--time-scale`-style pacing, and uninitialised reads. So the honest statement of 1.5's state on upstream main is: one game-visible read to move (row 1), two input hold-timer groups that matter only to input-level scenarios (rows 5, 6, 11), the rest presentation.

### 1.3 Existing proofs, in one line each

- His own: in-process, one scenario twice, 750 ticks, heap shifted, clock origin shifted (`determinism.md:9-26`, V). Our same-process-count proof is only meaningful past it for: five processes, three level changes, a wider hash, 3,300 ticks (S, P1a, P5).
- Not shown by anyone: the windowed app, other hosts or compilers, a memory checker (T7 partial), the bot driving a session through many level changes (T6 green only on the fork's own main, S).

## 2. SPLIT

### 2.1 Stays private (the fork's lab patch set)

Basis: GPL and the fork rules in `docs/decisions.md` lines 31, 36, 146 and 196 (V: fork published as a public GitHub fork with lab and cheat verbs flag-gated and off by default; the maintainer keeps upstream a clean reimplementation until 1.0, so the fork's additions are not upstream PRs now; AGENTS.md: no patch text in this repo). Also his own line against it: "New verbs only for d2d's own tests" (`modding.md:316`, V).

| Stays ours | Why |
|---|---|
| `DevctlDriver`, the verbs `clock`, `lockstep`, `timescale`, `step` and the deferred-reply plumbing (`Channel::defer/reply/wait`) | He declined exactly this on devctl (his 2026-12-05 comment on #855, section 3) |
| The lab verbs, `--lab-verbs`, frame feed, vault, direct-equip, `hash`, `events`, `scenario-setup` verbs and their `*_d2d.py` tests | He wants those tests to move off devctl, not grow (`modding.md:333-334`, V; Fable review section 2, S) |
| Bot-side journal and compare (`internal/d2dctl/journal.go`, `cmd/d2ddet`, `tools/d2ddet`) | Our repo; it is the second oracle and the first-divergence finder |
| The session-tier `AppSession` as wired to our socket and to the bot's dump read path | Needed by the bot (`apps/d2d/devctl/verbs.hpp:65` binds verbs to the UI objects, S) |

### 2.2 Can go upstream under the contract

All of it is d2d tooling, not a game.exe claim, which the contract text does not anticipate (section 5, question 2). Candidates, in the shape he asked for (C++ tests first, no socket, no wall clock):

- the cross-process, level-change determinism test (P1a);
- the injectable frame time source and a stepping source for the headless loop (P1b, the part of #855 he wants);
- the state-hash library with its mutation tests (P3, P3b);
- the runner skeleton: a `GameSession`-like owner of World and tick, `Driver`, `ScriptDriver`/`PolicyDriver`, setup operations sealed at tick 0, event log (P2, P4 world tier), as C++ tests;
- later, separate offers: the JSON reader (his plan places files after the language binding, `modding.md:302-310`), the level-build wait (a 1.5 item).

## 3. PR LADDER

Smallest first, one claim per PR (contract, "One claim per PR"). The contract also says at most one open PR per topic bundle unless the maintainer says otherwise (`docs/contracts/upstream-pr.md:140`), so the ladder is serial by default: PR n+1 opens after PR n is merged or answered. The cap of 5 open (contract line 125) is a ceiling, not a plan; all five rungs below are one topic. Each PR's proof is a differential of our own code against itself, since none is a game.exe claim (section 5, question 2).

| PR | Claim (one line) | Size | Proof shape |
|---|---|---|---|
| **1 (first)** | `test: the World's run is the same across five processes and three level changes` | tests only, no engine change (ours: P1a method on his main) | Two-runs-identical: the existing hash and command chooser of `tests/game/test_world_determinism.cpp`, run twice in one process (his form) and as five separate processes at once for 1,000 ticks with three `arrive()` calls; N=5-parallel-identical: five per-tick hash streams byte-equal, repeated in rounds, and a different seed differs (controls). Limits: one host and compiler; levels beyond Blood Moor and two more; hash covers what his `state_hash` covers (`determinism.md:12-14`). Existing evidence: sr-p1a-kill-test-2026-12-17.md (S, 4 rounds; the address-randomisation setting for that run was not recorded, U) |
| 2 | `main: one injectable frame time source; headless stepping gives one 40 ms tick per frame` | about 3 files (`main.cpp:848,1418`, a `time_source.hpp`, a test) | Default source = today's `SDL_GetTicks() - start_ticks`, behaviour unchanged with it (all of his tests and `tools/presubmit.py --quick` unchanged, contract "Nothing else moved"); stepping source: N frames = N ticks (unit test, as P1b's `test_sr_p1b_stepping`, S); two runs identical and five parallel headless runs identical across level changes, via a test that builds the loop with the stepping source. Level builds waited under the stepping source (the fork's switch, S) or recorded as a limit. Credits #855 |
| 3 | `game: d2d.statehash/1, a wider state hash with an event log in tick order` | library + tests | Mutation cases (each hashed field changed changes the hash; the fork has 548, S sr-p3b-hashfix), two runs and five parallel runs equal; the not-covered list in the body as limits, not choices (Fable review D11). Maps onto his 1.4 event list (`modding.md:113-119`); whether it changes the `Event` variant is U |
| 4 | `tests: a headless runner owns the World and its tick (WorldSession, Driver, setup operations sealed at tick 0)` | library + tests, C++ scenarios only, no JSON | The 1.5 "Done when" literally (`modding.md:128-131`): a scenario with monsters, missiles and drops run twice gives the same event log and hash at fixed ticks; N=5 parallel processes identical; the include check that the runner has no clock, thread or socket header (S, sr-p2-loader). Setup operations that are today's `debug` setters move here (the ask he made, `modding.md:327-329`) |
| 5 | `d2d: --scenario for the headless app` (app tier, the part upstream can carry without a socket) | medium | Only if PR 2 and 4 are in and he wants the app tier at all; proof: five parallel session-tier processes identical (S, sr-p4-driver) plus the stall/catch-up rules tested rather than bypassed (not tested today, S Fable review section 2). May stay ours; decide after PR 4 |

Not on the ladder: the JSON scenario file (offer later, after his binding), the socket adapter and every verb (ours, section 2.1), a T6 bot run as evidence (only on our own fork, one seed, Fable review F5).

**First PR named: PR 1, the cross-process determinism test.** It carries the smallest honest claim of the Fable review (section 4 of `docs/probes/sr-fable-review-2026-12-20.md`), changes no engine code, is the "Done when" of 1.5 in its multi-process form, and costs the maintainer nothing to merge or decline. It is also the proof PR 2 and PR 4 reuse.

## 4. RECOMMENDATION on #855

State (V, `gh pr view 855`, GET): open since our PR, head branch `feat/lockstep-clock`, 11 files, +310/-10, conflicts with his main by his own word. His comment of 2026-12-05 is the last human word on it. His words:

- "I'm not going to merge it as it stands" and that it lands in two places of the plan: "1.5 Determinism asks for every game-visible time to come from the World's tick ... by your own note the input, pad and heartbeat timers stay on `SDL_GetTicks`, so a lockstep run isn't yet deterministic the whole way. 1.5 has to move (or mark as presentation only) every one of those reads, and it touches the same lines in `main.cpp`."
- "devctl stays a development tool, with new verbs only for d2d's own tests, and ... scripted runs belong in a headless scenario runner that owns its GameSession and tick: no socket, no wall clock. `clock`, `lockstep`, `timescale` and `step` build the same thing on devctl instead."
- "the answer to the plan's open question ('#855: the scenario runner's clock, or a stopgap?') is the scenario runner. A stopgap on devctl would be one more thing to take out later."
- "What I'd like to keep is the idea at its core: one source of game time that isn't the wall clock ... a PR that does 1.5 as the plan describes (every time read moved to the tick or noted, and two runs of a scenario with monsters, missiles and drops giving the same event log and state hash) would be very welcome, and your clock is a good start for it. If not, when 1.5 lands it will credit this PR."
- "I'll leave this open for a few days in case you want to answer, then close it." (the PR was still open when read on 2026-12-23, V)

**Recommend: supersede it with PR 1 and PR 2 of the ladder; do not rebase #855.** Reasons:

1. A rebase brings back the four devctl verbs and `Channel::defer/reply/wait` (V, `gh pr view` file list: `devctl.cpp`, `devctl.hpp`, `lockstep.cpp`), which is exactly what he said he would not take. Stripping them is a new PR anyway.
2. What he wants to keep is the time source, which is PR 2: row 1 of the table, one seam, default behaviour unchanged. That is a smaller diff than #855 and is the shape he described ("every time read moved to the tick or noted").
3. His condition is a proof, not a clock: two runs of a scenario with monsters, missiles and drops with the same event log and hash. #855's only proof was a weak hash with no monsters (its own body says so, V). PR 1 supplies the missing proof first, so PR 2 lands onto a measured baseline instead of a claim.
4. His table (`determinism.md:61-86`) already answers the "timers stay on `SDL_GetTicks`" objection for all rows except 5, 6 and 11, which this doc classifies (section 1.2). PR 2 can say so in two lines.
5. The lockstep verbs keep working in the fork (our own `DevctlDriver`, section 2.1), so nothing on our side waits for #855.

What this needs from the owner, not from this lane: closing #855 and any comment on it are outside the standing go (contract line 125: closing and "comments anywhere else" need the owner's go). If PR 1 is opened first and the owner wants #855 closed with a pointer, that is the owner's decision. This doc drafts no text for him.

## 5. Open questions for the owner

1. Close #855 (or let the maintainer close it) once PR 2 exists, and with or without a pointer comment? Outside the standing go.
2. The upstream-pr contract demands a game.exe differential for every claim (`upstream-pr.md`, first requirement). These PRs claim determinism of d2d, not a game.exe rule (#855's own body: "Not a game.exe claim: this is a d2d tool"). May the lane open tooling PRs on the contract's other gates (one claim, pr_guard clean, verifier report, no test cheats), with the differential replaced by the two-runs and N=5 tests? Without an answer the lane would treat each PR as `PROOF: incomplete` under the letter of the contract.
3. The ladder is one topic; contract line 140 allows one open PR per topic bundle. Serial (PR 1, then 2, ...) as written, or may two be open if the maintainer says so?
4. Is a PR that only adds a test (PR 1) worth the maintainer's attention before he has said what 1.5 should look like? He asked for 1.5 as a whole; PR 1 is smaller than what he asked. I think it is a good first PR, but it is the owner's call.
5. Whether the owner wants PR 5 (app tier) at all, or the app tier stays ours and only the world tier goes upstream (the maintainer's text describes a runner that owns the session, not a headless app loop).

## 6. Dead ends and U list

- U: whether an upstream `Event` variant change is needed for PR 3 (`world.hpp:133` named in the plan; not re-read).
- U: the argument source of every `now` in `components/rules/*` (row 20).
- U: whether PR 2's stepping source needs the fork's level-build wait or whether upstream's own threads never reorder a tick (P1a on upstream main passed without it, S, but only for the world tier).
- U: the address-randomisation setting of the P1a run.
- Not done: running anything. Every number cited from a record is S, not re-run here.

## Shared-file lines for the merger

None: the card (TASK-75559) carries the title and result; no BACKLOG, INDEX or CHANGELOG line is needed beyond what the merge generates.
