# Verifier report: upstream ladder PR2 (injectable frame clock)

> status: verifier report, 2026-12-23 (card verifyl2). Independent adversarial pass under `docs/process/upstream-pr-standard.md` section 5 for `docs/research/pr-ladder2-frame-clock-evidence-pack.md` (branch agent/ladder2). Subject: fork branch `ladder2-frame-clock`, tip `76bce7745fb976a133f627feb0e958289845a0f6`, one commit on upstream main `4c5eb09ce` (8 files, +344 -3). Evidence scripts: `ladder2-evidence` `f5f1489095f1`. The branch under test was not modified. Nothing was posted to GitHub.

Tags: V = run or read by this verifier in this pass (how stated), S = taken from the pack, U = not checked.

## Verdict

**GO WITH FIXES.** The code does what the claim says and I found no bug in it. The default path gives the same milliseconds as before. Stepping gives one World tick a frame in the real loop. pr_guard and clang-tidy are clean when re-run. One real test gap: flipping the default to stepping passes every test in the PR, the pack's end-to-end script and upstream's `smoke_d2d` (finding 1). Three wording fixes are needed in the PR body or test comments (findings 2 to 4). Fix 1 should land before the go. Fixes 2 to 4 are text only. 5 to 8 are optional or the owner's call.

## Setup (V)

- Baseline: the pack's own Release build (`~/d2d-lab/ladder2-build`, GCC 16, `-O3`, test asserts kept: `tests/CMakeLists.txt` strips `-DNDEBUG`). I ran it read-only: unit exit 0 (`1000000 wall cases alike`), world exit 0 (`750 ticks alike`; 8 kills, 2 drops, 7 missile-ticks, which matches the pack), e2e exit 0 (`580 frames = 580 ticks, steps [120, 160]`).
- Mutant builds: a throwaway fork worktree, detached at the tip. Each mutant compiled `main.cpp` and the two tests with the pack's exact commands (`ninja -t commands`, source paths rewritten to the throwaway tree, objects to a scratch dir) and relinked `d2d` against the pack's other objects. The unmutated scratch build reproduces the baseline (all checks exit 0). The tree was restored after every compile (`git checkout`, 0 changed files each time) and the worktree is removed.
- Every d2d launch: `--headless --no-video`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null SDL_VIDEODRIVER=dummy`, `PULSE_SERVER` and `PIPEWIRE_*` unset, hard `timeout`, `nice -n 19`, all through `tools/agentrun.sh verifyl2 --ttl`. I never launched d2d without `--headless`, so the exit-2 refusal is read only (U as a run).
- I added one check of my own: a default-path end-to-end (`default_d2d.py`). It is the pack's script without `--frame-clock`, and it asserts that the game clock is NOT tick-quantised. On the base build: `595 frames, 249.2 ticks of game ms, 149/149 steps not a multiple of 40`.

## Attacks and results

### 1. The default path really is unchanged (V read, V run)

- Old: `const auto start_ticks = SDL_GetTicks();` (Uint64) and later `std::uint32_t(SDL_GetTicks() - start_ticks)`. New: `WallClock` reads `SDL_GetTicks` once at construction, at the same program point (`main.cpp:853`), and returns `std::uint32_t(read_() - start_)`. The arithmetic is identical (64-bit subtraction, then truncation), so wrap behaviour is identical. Truncating before subtracting would also be equivalent modulo 2^32.
- No other reader of `start_ticks` exists (grep of the tip: the only hits are the new comment and the clock). `now_ms` is computed once per loop iteration, and no `continue` or `break` of the main loop comes before it (lines 958-1425, read).
- First frame, pause and resume: these live in `rules::GameClock::advance` (`components/rules/world/game_clock.hpp`) and `ClientSession::walk` (`session/walk.cpp:518-547`), both untouched. Their input is the same number as before.
- Other wall readers are untouched: the watchdog heartbeat (stored from `frame_start_ns`, line 985), the pad timer (1111), the frame pacer, and the slow-frame and phase stats (`t_after_*`). The watchdog therefore keeps working under stepping.

### 2. Stepping is one World tick a frame in the real loop, not just the mirror (V read, V run)

- Chain (read): `main` `now_ms` (+40 a frame) goes to `session.update(frame_ms)`, then `clock.advance` (passed = 40, so not a stall and under the 5-tick cap, game_ms += 40), then `walk`'s loop `frame_ms - world_ms >= kTickMs && ticks < 5`, which runs exactly 1 tick.
- Exceptions in the real loop, all pre-existing session behaviour: the first in-game frame runs **0** ticks (`walk.cpp:518` sets `world_ms = frame_ms` when `last_ms == frame_ms`); a paused local game runs 0, as it should; frontend screens advance the stepping clock without ticking.
- e2e re-run on the real binary: 580 frames = 580 ticks, every step a multiple of 40. The real-loop chain holds.

### 3. New mutants (V; six classes the pack did not try; 4 checks each: unit, world, pack e2e, my default e2e)

| # | Class | Edit | unit | world | e2e | default-e2e | Killed by |
|---|---|---|---|---|---|---|---|
| N1 | off-by-one at the tick boundary | `SteppingClock` returns the value before the step (first frame 0) | **fail** | **fail** ("frame 0 ran 0 World ticks") | pass | pass | in-tree tests |
| N2 | frame clock read twice a frame | extra `frame_clock->now_ms()` in the pad block (main.cpp) | pass | pass | **fail** (1194 ticks over 597 frames) | pass | pack e2e only (not in the PR) |
| N3 | default flag value flipped | `options.hpp`: `frame_clock = "stepping"` | pass | pass | pass | **fail** | **only my default e2e**; upstream `smoke_d2d` also passes (V run, exit 0) |
| N4 | refusal removed | `if (false && g_step_clock && !headless)` | pass | pass | pass | (not run) | nothing (headless runs cannot see it) |
| N5 | counter too narrow | `SteppingClock::ms_` as `uint16_t` | **fail** | pass | pass | pass | unit only (wraps at frame 1638; the world test runs 750 frames) |
| N6 | pad timer moved onto the frame counter in stepping | `pad_now = g_step_clock ? frame_count*40 : SDL_GetTicks()` | pass | pass | pass | pass | nothing (L3 territory: the pad is presentation and no test pins it) |

Together with the pack's M1 to M5: of 11 mutants, the PR's own in-tree tests kill M1, M3, M4, N1 and N5 (all in `frame_clock.hpp`). **Every main.cpp/options mutant (M2, M5, N2, N3, N4) survives the PR's tests.** That is the pack's L2, but N3 is worse than L2 says. A flipped default is the one regression that breaks the PR's headline claim ("the default is unchanged"), and nothing the maintainer will run catches it, upstream's `smoke_d2d` included.

### 4. Blast radius (V read)

- CLI: `--frame-clock` uses CLI11 `IsMember({"wall","stepping"})`, default `"wall"`. Exit 2 for the refusal matches the file's other usage errors (`main.cpp:2318`, `:2321`, `:2327`). README row added. Nothing reads it from `d2d.cfg`.
- `determinism.md`: the table row is updated and consistent with `frame_clock.hpp`. The prose is not: line 22 ("The app's clock starts at its first frame's wall time") and the "one game-visible clock" section (`GameClock` is "the wall clock, less...", and "What must run on regardless reads the wall (`ClientSession::wall_ms`)") are now true only for the default. Under stepping, `ClientSession::wall_ms` is the stepping clock, so the game-menu animations and pad and touch hold timers run at 40 ms a frame.
- `docs/design/modding.md` 1.5: the PR does not touch it. Its "Done when" is two runs of one **scenario**. The PR's two-run and N=5 proof runs on the World-tier mirror, not a scenario through the app. The body says "Proof is the 1.5 kind", which is fair as long as it does not imply 1.5 is done.
- `kFrameTickMs = 40` copies `rules::GameClock::kTickMs` with only a comment tying them together.
- Under stepping the "alive: N frames/5s" line fires every 125 frames (observed about every 2.3 s of wall time). The pack already lists this in L3.

### 5. pr_guard and clang-tidy (V run)

- `python3 tools/pr_guard.py 4c5eb09ce 76bce7745…` in the pack's clean checkout: `0 FAIL, 0 WARN`, exit 0.
- clang-tidy 23.1.5 with the repo `.clang-tidy` (WarningsAsErrors `*`) on `test_frame_clock.cpp`, `frame_clock.hpp`, `options.cpp`, `test_frame_clock_world.cpp`, `main.cpp`: exit 0 and 0 diagnostics for each. Canary: a 2-letter variable added to `main.cpp` in the throwaway tree, with a compile database rewritten to that tree, was caught (`readability-identifier-length`). So the zero is real and not a skipped file. CI's clang-tidy 21 is still U.

### 6. Honesty of the PR body (V read)

- L3 (pad, devctl timing, pacer, watchdog) is accurate against the code.
- L1 is accurate in substance but cites the wrong file (finding 2).
- The "What changes" sentence "so a headless run does not depend on how fast the host is" is wider than the evidence. The game clock does not depend on host speed. Which frame a devctl command lands on still does (L3), so two app runs are not identical (finding 3).

## Findings

1. **HIGH: the default is not pinned by any test.** N3 (default `"stepping"`) passes the unit and World tests, the pack's e2e and upstream `smoke_d2d`. Recommendation: add to `tests/test_frame_clock.cpp` (no process launch, pr_guard-safe) `assert(Options{}.frame_clock == "wall")` (`options.hpp` is reachable through `test-includes: apps/d2d`). Better still, move the selection into the header (`make_frame_clock(bool stepping, WallClock::Read)`) and test both branches, which also kills M5. Re-run pr_guard and tidy afterwards. Add N3 (and N1, N2, N5) to the body's mutation table.
2. **MEDIUM: the mirror's citation is wrong.** The World tick loop is `apps/d2d/session/walk.cpp:518-547` (`ClientSession::walk`), not `session/update.cpp:93-120`: update.cpp only advances `GameClock`. The mirror also differs at frame 0. The real loop runs 0 ticks on the first in-game frame; the mirror runs 1 (it starts `world_ms` at 0). Recommendation: fix the test's header comment, the `play()` comment, pack 4.2 and L1 to name walk.cpp and this frame-0 difference.
3. **MEDIUM: one sentence in the body says too much.** Change "so a headless run does not depend on how fast the host is" to "so the game time a headless run sees does not depend on how fast the host is (when devctl commands arrive still does, see limits)".
4. **LOW-MEDIUM: `determinism.md` prose is stale under stepping** (line 22, and the `GameClock`/`wall_ms` paragraph). Recommendation: one clause each, "(the wall by default; under `--frame-clock stepping`, the stepping clock)". A maintainer checking the table against the prose will notice otherwise.
5. **LOW: tie `kFrameTickMs` to the game clock.** Use `static_assert(d2d::client::kFrameTickMs == d2d::rules::GameClock::kTickMs)` in `test_frame_clock_world.cpp`, which already includes both, so the header stays free of the include.
6. **LOW: the "Refusal (exit 2)" is checked by hand only** (N4 survives). No fix without a non-headless launch. Keep it as a stated limit and say in L2 that the refusal has no test.
7. **LOW: body details.** "Labels: test, documentation" are the maintainer's to set (the standing go excludes labels), so word it as a suggestion. "How to re-check" needs `-DD2D_WERROR=OFF` on GCC 16 (the pack's own build note).
8. **OWNER (L7): flag or seam only.** The public `--frame-clock` flag is an app-level commitment that the maintainer's #855 comment did not ask for. It is the main thing he might object to. Decide before opening: keep it and say it is removable, or have a seam-only variant ready.
> update 2026-12-27: PR #855 (lockstep clock) was closed by the owner on 2026-12-27 (V, gh read); it no longer counts toward the cap of 5 open PRs.

## Not done (U)

- App-tier two-run identity under stepping (devctl timing makes it non-repeatable without lockstep verbs; L3).
- Whole `ctest`, `presubmit.py`, other compilers and platforms, CI's clang-tidy 21.
- A non-headless launch of any build (the refusal).

## Artifacts

Logs and scripts on the worker host under `~/d2d-lab/fork/verifyl2-out/` (`runall.log`, `N*.{unit,world,e2e,def}.log`, `smoke-*.log`, `tidy-*.log`, `default_d2d.py`, `mut.sh`, `scratchbuild.py`). These are outside the repo and not part of any PR.
