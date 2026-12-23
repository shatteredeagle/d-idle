# Ladder PR 2: one injectable frame time source, headless stepping of one World tick a frame

> status: current, 2026-12-23 (card ladder2). Evidence pack for upstream PR 2 of the 1.5 ladder (`docs/research/upstream-1-5-scenario-runner-plan.md`, section 3). Nothing is pushed to GitHub, posted or opened: the fork branch is on the private forge only (AGENTS.md "The private d2d fork"). The patch is NOT in this repo (GPL). No game.exe claim is made.

Tags: **V run** = run by us this session, output quoted; **V read** = read in the source; **S** = shown by an existing record; **I** = inferred; **U** = unverified.

## 0. PROOF status and the exception

**PROOF: complete under the owner's 1.5 proof bar** (owner decision 2026-12-23, relayed by the coordinator): for the 1.5 tooling ladder the proof is two-run identity + N=5 parallel identical runs + mutation tests, instead of a game.exe differential (the claim is about d2d, not a game.exe rule; the contract's first requirement, `docs/contracts/upstream-pr.md`, cannot apply). Under the letter of the contract this PR is `PROOF: incomplete`; the exception is recorded on the card. The rest of the standard holds: one claim, pr_guard 0/0, upstream tests, tidy, limits written, an independent verifier before opening (section 8: NOT yet done).

## 1. The claim (one)

`main`'s frame clock is read through one seam (`FrameClock`). The default (`WallClock`) gives exactly the milliseconds the loop gave before; `--headless --frame-clock stepping` (`SteppingClock`) gives one World tick (40 ms) a frame, whatever the wall says. This is row 1 of the plan's table (`apps/d2d/main.cpp:848` start, `:1418` read); it credits PR 855's clock seam.

## 2. The change (fork branch `ladder2-frame-clock`, one commit on upstream main `4c5eb09ce`)

Private remote, pushed 2026-12-23: branch `ladder2-frame-clock`, tip `76bce7745fb976a133f627feb0e958289845a0f6` (author is the owner's GitHub identity, no trailer, as the standard asks). Evidence scripts (not part of the PR) on branch `ladder2-evidence`, tip `f5f1489095f1f68c628e183e0093a247172b2102`, under `tools/ladder2/`.

| File | Change |
|---|---|
| `apps/d2d/frame_clock.hpp` (new, 47 lines, no SDL) | `FrameClock` (`now_ms()`), `WallClock` (reads a `std::uint64_t(*)()`, remembers the value at construction, returns `std::uint32_t(read() - start)`), `SteppingClock` (`ms_ += 40`) |
| `apps/d2d/main.cpp` | `start_ticks` (was `:848`) becomes `frame_clock` (stepping when `--frame-clock stepping`, else `WallClock` over `SDL_GetTicks`); `now_ms` (was `:1418`) is `frame_clock->now_ms()`; stepping without `--headless` is refused (exit 2); the rest of the `SDL_GetTicks` reads are untouched |
| `apps/d2d/options.{hpp,cpp}`, `README.md` | `--frame-clock wall|stepping` (default wall) |
| `docs/design/determinism.md` | the table row for `now_ms` says where it comes from now |
| `tests/test_frame_clock.cpp`, `tests/game/test_frame_clock_world.cpp` | the two tests below |

Diffstat: 8 files, +344 -3 (tests 277 of those). Every caller of the changed read: `now_ms` is the only user of `start_ticks` (grep, V read); `now_ms` goes to `session.update` and the screens as before.

## 3. What is decided for the other time reads (this PR only)

Plan rows 3 to 10 and 12 to 20 stay exactly as they are and stay in the maintainer's own table (`determinism.md` "presentation"). Row 11 (`wall_ms`) is `session.update`'s `frame_ms` argument (`apps/d2d/session/update.cpp:93`, V read), so it follows the frame clock with no code change. Rows 5 and 6 (`pad_now`, `pad_dt`, `Gamepads::changes()`'s `refresh(SDL_GetTicks())`) are NOT moved: they stay presentation (input), as the maintainer's table has them. A pad scenario therefore still has wall-timed cursor speed under stepping (limit L3). Moving them is a separate claim.

## 4. Proof (all V run on the worker host, Release build, GCC 16, `-DD2D_WERROR=OFF`)

Build: `cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF && ninja test_frame_clock test_frame_clock_world d2d`. (`-Werror` stops on `ui.cpp` with GCC 16, a file this PR does not touch; same on upstream main, S: `docs/d2d-fork.md`.)

### 4.1 Default path unchanged (V run)

`test_frame_clock`: `WallClock` against the old expression `std::uint32_t(SDL_GetTicks() - start_ticks)` on a fake wall: 2,000 runs x 500 frames = **1,000,000 cases, 0 mismatches**, start values from 0 up to above 2^32 and frame gaps up to 2^32 (the 32-bit wrap); start read at construction, not at the first frame. Output: `frame clock: ok, 1000000 wall cases alike, 100000 steps`. Since `now_ms` is the only changed value and it is equal for equal wall input, every downstream value (session, screens, World ticks) is equal: the "hash of a scripted default run" is equal by construction (I, from the equality plus the caller list). A direct hash of a real wall-driven run does not exist (a wall-driven run is not repeatable, which is the point of this PR).

### 4.2 Stepping gives one tick per frame (V run)

- `test_frame_clock`: 100,000 `SteppingClock` frames, frame n = n x 40 ms, with the fake wall jumping by 123,456,789 ms every 7th frame (a stalled host).
- `test_frame_clock_world` (needs the game data): drives the frame loop of `ClientSession::update` (`rules::GameClock::advance`, then World ticks while a tick's worth has passed, at most 5; **a mirror of `session/update.cpp:93-120`, not the session itself**, limit L1) for 750 frames with a stepping clock, a Barbarian in the Blood Moor, the nearest monster attacked every 5th tick, monsters held to one hit near the player: **every one of the 750 frames ran exactly 1 World tick**; the run has 8 kills, 2 drops, 7 missile-ticks, 11 log lines.
- Headless d2d end to end (`frame_clock_d2d.py`, evidence script on the evidence branch): `d2d --headless --frame-clock stepping --no-save --no-video --start-screen ingame`, 150 pairs of devctl `info` (frame) and `state` (clock): every clock step a multiple of 40 ms (steps seen: 120 and 160), 535 frames = 535 ticks (a second run: 537 frames = 538 ticks; the pair of verbs is a frame or two apart). On wall time 150 samples 10 ms apart would be far short of that. The refusal of stepping without `--headless` (exit 2) was checked once by hand on the unmutated build with dummy video and audio and a 10 s timeout, not in the script, because a mutant that does not refuse would open a window.

### 4.3 Two runs identical (V run)

`test_frame_clock_world` plays the 750 frames twice in one process (second run after a shifted heap: 64 blocks of 97 x n bytes allocated; its own `SteppingClock`), comparing a per-frame state hash (the hash of the maintainer's `test_world_determinism`: rng, players, monsters, missiles, ground items) and the log (kills, drops, player events): `stepping clock: ok, 750 ticks alike`, exit 0.

### 4.4 N=5 parallel identical (V run)

`n5.sh`: five processes of `test_frame_clock_world --hashes` started at once (nice 19), each printing `<tick> <hash>` for 750 ticks:

```
e9347f52cdba405fb074eeb9f2129c0d1476f0e25f29e7f53e3dad0c37460381  h1.txt ... h5.txt  (all five the same sha256)
3750 lines total (5 x 750); 716 distinct hashes in a stream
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

Five of five killed; logs `mut-*.log` on the worker host. M2 and M5 are only caught by the end-to-end script, which needs the game data and a process launch, so it is NOT in the PR (pr_guard fails a new process-launching test without the maintainer's `security-reviewed` label, which is the maintainer's to give): in the PR the wiring in `main.cpp` has no test of its own (limit L2). The script can be attached to the PR conversation as evidence, as the standard allows.
(A first run of the chain contaminated the later mutants because a restored header kept an old mtime; the script now `touch`es it, the table is from the clean re-run.)

### 4.6 Their gates

- `python3 tools/pr_guard.py upstream/main HEAD`: **0 FAIL, 0 WARN** (V run; an earlier run with the process-launching python test in the branch gave 5 FAIL, which is why it is out).
- Upstream tests: `ctest -R "test_world_determinism|test_game_clock|test_frame_clock"` 4 of 4 passed; `ctest -R ^smoke_d2d$` (headless d2d over devctl, dummy audio) passed (43 s). **The whole `ctest` was not run** (about 560 test programs; the change touches `main.cpp`, `options.*` and one new header only): limit L5.
- clang-tidy on changed lines: see section 4.7.
- `tools/presubmit.py --quick` was started and did not finish inside 10 minutes on the loaded worker host: **not run to the end** (U).

### 4.7 clang-tidy (`tidy.sh`: clang-tidy -p build on the four changed translation units, keep findings on added lines)

V run, clang-tidy version 23.1.5 with the repo `.clang-tidy`, `-p` the build dir: `apps/d2d/options.cpp`, `apps/d2d/main.cpp`, `tests/test_frame_clock.cpp`, `tests/game/test_frame_clock_world.cpp` (the header is included by all of them): **0 diagnostics in total, 0 on changed lines**. (CI uses clang-tidy 21; the local version may differ: U for CI's exact set.)

## 5. Limits (go in the PR body)

- L1 The World-tier test mirrors the session's tick loop; it does not run `ClientSession::update` (that needs a scene, audio and a framebuffer). A change in `update.cpp` could break the mirror without failing the test.
- L2 `main.cpp`'s use of the seam is covered only by the end-to-end script (needs the game data, a launched process), not by a test in the PR.
- L3 Not determinism of the app tier: devctl commands arrive at wall times, `pad_dt`/`pad_now` and the gamepad refresh read `SDL_GetTicks` (plan rows 5 and 6), the frame pacer and the watchdog stay wall (presentation). Under stepping the frame pacer still runs at its normal rate (use `--fps-cap` to change it). The 5-second "alive" log line counts game ms under stepping.
- L4 One host, one compiler (GCC 16), Release; Windows, macOS and mobile builds not built or run (U). Level builds are not waited for under stepping (the fork has a switch for that; upstream has none): the World-tier test builds its levels before the first tick, and the thread order of a level build in the app was not examined (U, the plan's section 6).
- L5 Whole `ctest` and `presubmit.py` not run (section 4.6).
- L6 No independent verifier has run yet (section 8).
- L7 The maintainer's 2026-12-05 comment on #855 asks for the runner to own its tick "no socket, no wall clock". `--frame-clock stepping` is an app-tier option; it is offered as the smallest piece he said he wanted ("one source of game time that isn't the wall clock"), not as the runner. He may prefer it without the flag (the runner passes the clock itself): the header does not need the flag.

## 6. PR body draft (credits #855; the standard's template)

**Title:** `d2d: one injectable frame time source, and headless stepping of one World tick a frame`

```
## What changes
main.cpp read the frame clock straight from SDL_GetTicks (the frame's now_ms, the time every screen draws by and the
session ticks the World from). It now reads it through one FrameClock. The default is the wall, with the same milliseconds
as before. `--headless --frame-clock stepping` gives one World tick (40 ms) a frame whatever the wall says, so a headless
run does not depend on how fast the host is. This is 1.5's one game-visible read in main.cpp (determinism.md, the
frame's now_ms row); the other SDL_GetTicks reads in main.cpp are untouched and stay presentation in that table.
It builds on the clock seam of #855 (thank you for the review there): the verbs are not part of this, as you asked.

## Evidence from game.exe 1.14d
None: this is a d2d tool, not a game.exe claim. Proof is the 1.5 kind (modding.md "Done when"): see below.

## How to re-check
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release && ninja -C build test_frame_clock test_frame_clock_world d2d
build/tests/test_frame_clock                          # the wall clock equals the old expression (1,000,000 cases); stepping is n x 40 ms
D2_MPQ_DIR=<data> build/tests/test_frame_clock_world  # 750 frames = 750 World ticks; the run twice in one process
for i in 1 2 3 4 5; do D2_MPQ_DIR=<data> build/tests/test_frame_clock_world --hashes > h$i.txt & done; wait; sha256sum h?.txt   # five alike
python3 tools/pr_guard.py

## Limits
(the list of section 5 above, L1 to L7)

## Checklist
- [x] A test in tests/   - [x] pr_guard passes   - [ ] full ctest: not run (see limits)   - Labels: test, documentation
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

- Independent adversarial verifier (standard section 5): not run. Brief for it: break the claim; try a mutant outside the five (a `now_ms` call moved before the pad block, the clock called twice a frame, stepping with `--fps-cap`), a real session update instead of the mirror, a different host.
- Whole `ctest`, `presubmit.py --quick` to the end, other platforms.
- The owner's go to open the PR, and to post the comment. Push command (NOT run): `git push ghfork ladder2-frame-clock` then `gh pr create -R psi29a/d2decomped`.
- Open question for the owner: whether `--frame-clock stepping` belongs in the app at all or only the seam (L7).

## 9. Matrix and cards

No game.exe or skill matrix row changes. Card `ladder2` carries the proof-bar exception in its `result:`.

## Shared-file lines for the merger

None (generated from the card).
