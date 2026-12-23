# Ladder PR 2: one injectable frame time source, headless stepping of one World tick a frame

> status: current, 2026-12-23 (card ladder2; revised after the independent verifier, section 10, branch ladder2b). Evidence pack for upstream PR 2 of the 1.5 ladder (`docs/research/upstream-1-5-scenario-runner-plan.md`, section 3). Nothing is pushed to GitHub, posted or opened: the fork branch is on the private forge only (AGENTS.md "The private d2d fork"). The patch is NOT in this repo (GPL). No game.exe claim is made.

Tags: **V run** = run by us this session, output quoted; **V read** = read in the source; **S** = shown by an existing record; **I** = inferred; **U** = unverified.

## 0. PROOF status and the exception

**PROOF: complete under the owner's 1.5 proof bar** (owner decision 2026-12-23, relayed by the coordinator): for the 1.5 tooling ladder the proof is two-run identity + N=5 parallel identical runs + mutation tests, instead of a game.exe differential (the claim is about d2d, not a game.exe rule; the contract's first requirement, `docs/contracts/upstream-pr.md`, cannot apply). Under the letter of the contract this PR is `PROOF: incomplete`; the exception is recorded on the card. The rest of the standard holds: one claim, pr_guard 0/0, upstream tests, tidy, limits written, an independent verifier before opening (section 10: GO WITH FIXES, fixes applied).

## 1. The claim (one)

`main`'s frame clock is read through one seam (`FrameClock`). The default (`WallClock`) gives exactly the milliseconds the loop gave before; `--headless --frame-clock stepping` (`SteppingClock`) gives one World tick (40 ms) a frame, whatever the wall says. This is row 1 of the plan's table (`apps/d2d/main.cpp:848` start, `:1418` read); it credits PR 855's clock seam.

## 2. The change (fork branch `ladder2-frame-clock`, one commit on upstream main `4c5eb09ce`)

Private remote, pushed 2026-12-23: branch `ladder2-frame-clock`, tip `524e2d0f0ba21d6e88e2f5ee6bd954231f5d3a85` (the first tip `76bce7745f` was amended after the verifier, section 10; author is the owner's GitHub identity, no trailer, as the standard asks). Evidence scripts (not part of the PR) on branch `ladder2-evidence`, tip `f5f1489095f1f68c628e183e0093a247172b2102`, under `tools/ladder2/`.

| File | Change |
|---|---|
| `apps/d2d/frame_clock.hpp` (new, no SDL) | `FrameClock` (`now_ms()`), `WallClock` (reads a `std::uint64_t(*)()`, remembers the value at construction, returns `std::uint32_t(read() - start)`), `SteppingClock` (`ms_ += 40`), `make_frame_clock(mode, wall)` (the choice) and `frame_clock_refusal(mode, headless)` (stepping needs `--headless`), both testable without a process |
| `apps/d2d/main.cpp` | `start_ticks` (was `:848`) becomes `frame_clock` (`make_frame_clock`: stepping when `--frame-clock stepping`, else `WallClock` over `SDL_GetTicks`); `now_ms` (was `:1418`) is `frame_clock->now_ms()`; stepping without `--headless` is refused through `frame_clock_refusal` (exit 2); the rest of the `SDL_GetTicks` reads are untouched |
| `apps/d2d/options.{hpp,cpp}`, `README.md` | `--frame-clock wall|stepping` (default wall) |
| `docs/design/determinism.md` | the table row for `now_ms` says where it comes from now; three clauses in the prose (lines 22, 38, 56) say the wall is the default and what stepping changes |
| `tests/test_frame_clock.cpp`, `tests/game/test_frame_clock_world.cpp` | the two tests below |

Diffstat: see `git show --stat` of the tip (8 files; tests are the larger part). Every caller of the changed read: `now_ms` is the only user of `start_ticks` (grep, V read); `now_ms` goes to `session.update` and the screens as before.

## 3. What is decided for the other time reads (this PR only)

Plan rows 3 to 10 and 12 to 20 stay exactly as they are and stay in the maintainer's own table (`determinism.md` "presentation"). Row 11 (`wall_ms`) is `session.update`'s `frame_ms` argument (`apps/d2d/session/update.cpp:93`, V read), so it follows the frame clock with no code change. Rows 5 and 6 (`pad_now`, `pad_dt`, `Gamepads::changes()`'s `refresh(SDL_GetTicks())`) are NOT moved: they stay presentation (input), as the maintainer's table has them. A pad scenario therefore still has wall-timed cursor speed under stepping (limit L3). Moving them is a separate claim.

## 4. Proof (all V run on the worker host, Release build, GCC 16, `-DD2D_WERROR=OFF`)

Build: `cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF && ninja test_frame_clock test_frame_clock_world d2d`. (`-Werror` stops on `ui.cpp` with GCC 16, a file this PR does not touch; same on upstream main, S: `docs/d2d-fork.md`.)

### 4.1 Default path unchanged (V run)

`test_frame_clock`: `WallClock` against the old expression `std::uint32_t(SDL_GetTicks() - start_ticks)` on a fake wall: 2,000 runs x 500 frames = **1,000,000 cases, 0 mismatches**, start values from 0 up to above 2^32 and frame gaps up to 2^32 (the 32-bit wrap); start read at construction, not at the first frame. Output: `frame clock: ok, 1000000 wall cases alike, 100000 steps`. Since `now_ms` is the only changed value and it is equal for equal wall input, every downstream value (session, screens, World ticks) is equal: the "hash of a scripted default run" is equal by construction (I, from the equality plus the caller list). A direct hash of a real wall-driven run does not exist (a wall-driven run is not repeatable, which is the point of this PR).

### 4.1a The choice is pinned (V run, added after the verifier)

`test_frame_clock` also asserts `Options{}.frame_clock == "wall"`, that `make_frame_clock` of that default gives the wall (since construction) and of `"stepping"` gives 40, 80, ..., and the refusal table (`stepping` without `--headless` refused; `wall` and `stepping` with it, not). Flipping the default (the verifier's N3) now fails: re-run here, `Assertion Options{}.frame_clock == "wall" failed`, exit 134.

### 4.2 Stepping gives one tick per frame (V run)

- `test_frame_clock`: 100,000 `SteppingClock` frames, frame n = n x 40 ms, with the fake wall jumping by 123,456,789 ms every 7th frame (a stalled host).
- `test_frame_clock_world` (needs the game data): drives the frame loop of `ClientSession::update` (`rules::GameClock::advance` as `session/update.cpp:93-97` calls it, then World ticks while a tick's worth has passed, at most 5, as `session/walk.cpp:518-547` does; **a mirror, not the session itself**, limit L1; like the real loop the first frame runs no tick) for 750 frames with a stepping clock, a Barbarian in the Blood Moor, the nearest monster attacked every 5th tick, monsters held to one hit near the player: **frame 0 ran 0 World ticks and each of the other 749 frames exactly 1** (749 ticks in 750 frames); the run has 8 kills, 2 drops, 7 missile-ticks, 11 log lines. `static_assert(kFrameTickMs == rules::GameClock::kTickMs)` ties the two 40s together.
- Headless d2d end to end (`frame_clock_d2d.py`, evidence script on the evidence branch): `d2d --headless --frame-clock stepping --no-save --no-video --start-screen ingame`, 150 pairs of devctl `info` (frame) and `state` (clock): every clock step a multiple of 40 ms (steps seen: 120 and 160), 595 frames = 595 ticks on the re-run after the fixes (earlier runs 535/535 and 537/538; the pair of verbs is a frame or two apart). On wall time 150 samples 10 ms apart would be far short of that. The refusal of stepping without `--headless` (exit 2) was also run once by hand on the unmutated build with dummy video and audio and a 10 s timeout, not in the script, because a mutant that does not refuse would open a window. Its rule (`frame_clock_refusal`) is now tested in `test_frame_clock` (4.1a); that `main` calls it is not (L2).

### 4.3 Two runs identical (V run)

`test_frame_clock_world` plays the 750 frames twice in one process (second run after a shifted heap: 64 blocks of 97 x n bytes allocated; its own `SteppingClock`), comparing a per-frame state hash (the hash of the maintainer's `test_world_determinism`: rng, players, monsters, missiles, ground items) and the log (kills, drops, player events): `stepping clock: ok, 750 ticks alike`, exit 0.

### 4.4 N=5 parallel identical (V run)

`n5.sh`: five processes of `test_frame_clock_world --hashes` started at once (nice 19), each printing `<frame> <hash>` for 750 frames:

```
b44860f1779cade953f30645d19ffd9ba38c810413d2b8a55898ca921064b123  h1.txt ... h5.txt  (all five the same sha256; re-run on the amended tip)
3750 lines total (5 x 750 frames, one hash a frame)
```

### 4.5 Mutation tests (V run; `mutall.sh`, each mutant edits one file, builds, runs all three checks, restores)

Baseline (unmutated): unit exit 0, world exit 0, e2e exit 0. A mutant is killed when at least one check fails.

| Mutant | Edit | unit | world | e2e | Killed by |
|---|---|---|---|---|---|
| M1 | `SteppingClock::now_ms` reads `steady_clock` (a wall read reintroduced in the injected source) | fail | fail ("frame 39 ran 2 World ticks, not 1") | fail (steps not multiples of 40) | all three |
| M2 | `main.cpp` reads `SDL_GetTicks()` again instead of the clock (the injection bypassed) | pass | pass | fail | e2e only (main is not linked into the C++ tests) |
| M3 | `WallClock` start off by one | fail | pass | pass | unit only (the default path is not used in stepping) |
| M4 | stepping step is 41 ms | fail | fail ("frame 0 ran 5 World ticks") | fail | all three |
| M5 | `main.cpp` ignores `--frame-clock` | pass | pass | fail | e2e only |

The verifier's own mutants (section 10): N1 (stepping returns the value before the step) killed by unit and world; N2 (clock read twice a frame) by the end-to-end script only; **N3 (default flag flipped) was killed by nothing and is now killed by the unit test (4.1a)**; N4 (refusal removed): nothing could see it, now the rule is unit-tested but `main`'s call of it is not; N5 (16-bit counter) by unit only; N6 (pad timer moved onto the frame counter) by nothing (L3: the pad is presentation).

Five of five killed (the pack's M1 to M5); the verifier's N1 to N6 leave N2, N4's call site, N6 and the `main.cpp` wiring (M2, M5) to the end-to-end script or to no test: L2. Logs `mut-*.log` on the worker host. M2 and M5 are only caught by the end-to-end script, which needs the game data and a process launch, so it is NOT in the PR (pr_guard fails a new process-launching test without the maintainer's `security-reviewed` label, which is the maintainer's to give): in the PR the wiring in `main.cpp` has no test of its own (limit L2). The script can be attached to the PR conversation as evidence, as the standard allows.
(A first run of the chain contaminated the later mutants because a restored header kept an old mtime; the script now `touch`es it, the table is from the clean re-run.)

### 4.6 Their gates

- `python3 tools/pr_guard.py upstream/main HEAD`: **0 FAIL, 0 WARN** (V run; an earlier run with the process-launching python test in the branch gave 5 FAIL, which is why it is out).
- Upstream tests, re-run on the amended tip: `ctest -R "test_world_determinism|test_game_clock|test_frame_clock|^smoke_d2d$"` 5 of 5 passed (headless d2d over devctl, dummy audio, smoke 32 s). **The whole `ctest` was not run** (about 560 test programs; the change touches `main.cpp`, `options.*` and one new header only): limit L5.
- clang-tidy on changed lines: see section 4.7.
- `tools/presubmit.py --quick` was started and did not finish inside 10 minutes on the loaded worker host: **not run to the end** (U).

### 4.7 clang-tidy (`tidy.sh`: clang-tidy -p build on the four changed translation units, keep findings on added lines)

V run, clang-tidy version 23.1.5 with the repo `.clang-tidy`, `-p` the build dir: `apps/d2d/options.cpp`, `apps/d2d/main.cpp`, `tests/test_frame_clock.cpp`, `tests/game/test_frame_clock_world.cpp` (the header is included by all of them): **0 diagnostics in total, 0 on changed lines**. (CI uses clang-tidy 21; the local version may differ: U for CI's exact set.)

## 5. Limits (go in the PR body)

- L1 The World-tier test mirrors the session's tick loop (`update.cpp:93-97` for the game clock, `walk.cpp:518-547` for the ticks; frame 0 runs no tick in both); it does not run `ClientSession::update` (that needs a scene, audio and a framebuffer). A change there could break the mirror without failing the test.
- L2 `main.cpp`'s use of the seam (that it calls `make_frame_clock` and `frame_clock_refusal`, and that `--frame-clock` reaches `g_step_clock`) is covered only by the end-to-end script (needs the game data, a launched process), not by a test in the PR; the refusal's exit 2 has no test (a non-headless launch).
- L3 Not determinism of the app tier: devctl commands arrive at wall times, `pad_dt`/`pad_now` and the gamepad refresh read `SDL_GetTicks` (plan rows 5 and 6), the frame pacer and the watchdog stay wall (presentation). Under stepping the frame pacer still runs at its normal rate (use `--fps-cap` to change it). The 5-second "alive" log line counts game ms under stepping.
- L4 One host, one compiler (GCC 16), Release; Windows, macOS and mobile builds not built or run (U). Level builds are not waited for under stepping (the fork has a switch for that; upstream has none): the World-tier test builds its levels before the first tick, and the thread order of a level build in the app was not examined (U, the plan's section 6).
- L5 Whole `ctest` and `presubmit.py` not run (section 4.6).
- L6 The verifier's report (section 10) is the only independent check; it did not run a non-headless launch, other platforms or CI's clang-tidy 21.
- L8 `determinism.md` describes the game clock as the wall; three clauses now say that holds by default and what stepping changes. Under stepping `ClientSession::wall_ms` is the stepping clock too, so the game menu's animations and the pad and touch hold timers run at 40 ms a frame.
- L7 (owner: keep the flag, 2026-12-23) The maintainer's 2026-12-05 comment on #855 asks for the runner to own its tick "no socket, no wall clock". `--frame-clock stepping` is an app-tier option; it is offered as the smallest piece he said he wanted ("one source of game time that isn't the wall clock"), not as the runner. He may prefer it without the flag (the runner passes the clock itself): the header does not need the flag.

## 6. PR body draft (credits #855; the standard's template)

**Title:** `d2d: one injectable frame time source, and headless stepping of one World tick a frame`

```
## What changes
main.cpp read the frame clock straight from SDL_GetTicks (the frame's now_ms, the time every screen draws by and the
session ticks the World from). It now reads it through one FrameClock. The default is the wall, with the same milliseconds
as before. `--headless --frame-clock stepping` gives one World tick (40 ms) a frame whatever the wall says, so the game time a headless
run sees does not depend on how fast the host is (when devctl commands arrive still does, see Limits). This is 1.5's one game-visible read in main.cpp (determinism.md, the
frame's now_ms row); the other SDL_GetTicks reads in main.cpp are untouched and stay presentation in that table.
It builds on the clock seam of #855 (thank you for the review there): the verbs are not part of this, as you asked.

## Evidence from game.exe 1.14d
None: this is a d2d tool, not a game.exe claim. Proof is the 1.5 kind (modding.md "Done when"): see below.

## How to re-check
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF && ninja   # OFF only for GCC 16 (-Werror stops in ui.cpp, not touched here) -C build test_frame_clock test_frame_clock_world d2d
build/tests/test_frame_clock                          # the wall clock equals the old expression (1,000,000 cases); stepping is n x 40 ms
D2_MPQ_DIR=<data> build/tests/test_frame_clock_world  # 750 frames = 750 World ticks; the run twice in one process
for i in 1 2 3 4 5; do D2_MPQ_DIR=<data> build/tests/test_frame_clock_world --hashes > h$i.txt & done; wait; sha256sum h?.txt   # five alike
python3 tools/pr_guard.py

## Limits
(the list of section 5 above, L1 to L8; L8 says determinism.md's prose holds for the default clock)

## Checklist
- [x] A test in tests/   - [x] pr_guard passes   - [ ] full ctest: not run (see limits)   - Labels (the maintainer's to set): suggest test, documentation
Agent: Claude Code
```

Mutation results (M1 to M5, table in 4.5) go in the body as a short table. The commit message is two lines, as the standard asks.

## 7. Draft: comment on #855 (NOT posted)

> The owner approves the exact wording first. It is posted by no agent. Replace X and Y with the PR numbers once both are open; do not post before.

```
Thanks again for the review here, and for the plan in modding.md. We are not going to rebase this branch: the four devctl verbs
(clock, lockstep, timescale, step) and the deferred replies are the part you said you would not take, so they stay in our own fork.

The part you wanted to keep, one source of game time that is not the wall clock, is now offered as two smaller pull requests,
each with its own proof:
- #X  a test that the World's run is the same across five processes and three level changes (no engine change);
- #Y  the frame clock behind one seam (the default unchanged), with headless stepping of one 40 ms World tick a frame. It names
  this PR as where the seam came from.

With #X and #Y open this PR is superseded by them, and you are welcome to close it whenever suits you; we will not push to it again.
We are not promising anything further for 1.5 here: the runner and the rest of the table are yours to shape, and we would follow your lead.
```

(Order note: the plan's ladder puts the cross-process test first (PR 1) and this PR second, one open at a time unless the maintainer says otherwise, `docs/contracts/upstream-pr.md` line 140. Whether #X is merged before #Y opens is the owner's call: the comment waits for both numbers.)

## 8. What is missing

- Whole `ctest`, `presubmit.py --quick` to the end, other platforms, CI's clang-tidy 21.
- The owner's go to open the PR, and to post the comment. Push command (NOT run): `git push ghfork ladder2-frame-clock` then `gh pr create -R psi29a/d2decomped`.
- Decided (owner 2026-12-23): `--frame-clock stepping` stays an app flag (L7); the body says it is removable.

## 9. Matrix and cards

No game.exe or skill matrix row changes. Card `ladder2` carries the proof-bar exception in its `result:`.

## 10. Independent verifier (standard section 5)

Report: `docs/upstream/verifier-ladder2-2026-12-23.md` on branch agent/verifyl2 (tip 20034a2424), Opus, against tip `76bce7745f`. **Verdict: GO WITH FIXES.** It found no bug in the code; the default path gives the same milliseconds; stepping gives one tick a frame in the real loop (580 frames = 580 ticks); pr_guard 0/0 and clang-tidy 0 re-run clean (canary caught). Eight findings and what was done:

| # | Finding | Done |
|---|---|---|
| 1 HIGH | nothing pins the default (a flipped default passed every test and `smoke_d2d`) | `make_frame_clock` and `Options{}.frame_clock == "wall"` tested in `test_frame_clock` (4.1a); the flip now fails |
| 2 MED | mirror cited `update.cpp:93-120`; real tick loop is `walk.cpp:518-547`; frame 0 runs 0 ticks in the real loop | test comments, 4.2 and L1 fixed; the mirror now runs 0 ticks on frame 0 like the real loop (749 ticks in 750 frames) |
| 3 MED | "does not depend on how fast the host is" too wide | PR body sentence reworded (section 6) |
| 4 LOW-MED | `determinism.md` prose stale under stepping | one clause at lines 22, 38 and 56, in the same commit; L8 in the body |
| 5 LOW | `kFrameTickMs` only commented to equal `GameClock::kTickMs` | `static_assert` in `test_frame_clock_world.cpp` |
| 6 LOW | refusal checked by hand only | the rule is a function and unit-tested; the exit code and `main`'s call stay untested (L2) |
| 7 LOW | body: labels are the maintainer's; `-DD2D_WERROR=OFF` on GCC 16 | body fixed |
| 8 OWNER | flag or seam only | owner: keep the flag (L7) |

Re-run after the fixes (V run): `test_frame_clock`, `test_frame_clock_world`, `test_world_determinism`, `test_game_clock`, `smoke_d2d` pass; N=5 sha256 `b44860f1...`; end-to-end 595 frames = 595 ticks; pr_guard 0 FAIL 0 WARN; clang-tidy 0 diagnostics on the four translation units. One amended commit, `524e2d0f0ba21d6e88e2f5ee6bd954231f5d3a85`, force-with-lease pushed to the private forge only.

## Shared-file lines for the merger

None (generated from the card).

posted: 2026-12-23 PR opened https://github.com/psi29a/d2decomped/pull/1239 (fork branch ladder2-frame-clock, tip 524e2d0f0b) owner go: standing go + owner relay 2026-12-23 (coordinator)
posted: 2026-12-23 PR1 comment on #855 (superseded by #1238 and #1239) https://github.com/psi29a/d2decomped/pull/855#issuecomment-8003309651 owner go: AskUserQuestion in the decomp lane session, text approved 2026-12-23
