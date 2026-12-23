# Upstream ladder PR 1: the World's run is the same across five processes and three level changes (evidence pack)

> status: draft pack, 2026-12-23 (card ladder1). Rung 1 of `docs/research/upstream-1-5-scenario-runner-plan.md` (section 3). Tests only. The branch lives on the private fork (never posted); no patch text is in this repo (GPL). Nothing was posted to GitHub.
> PROOF: complete for the claim as narrowed below, under the owner's 2026-12-23 proof bar for the 1.5 tooling ladder (two-run identity + N=5 parallel identical runs + mutation tests INSTEAD of a game.exe differential). There is no game.exe claim in this PR. Independent verifier pass (Opus, card verifyl1, 2026-12-23): **GO WITH FIXES**; report `docs/upstream/verifier-ladder1-2026-12-23.md` on branch `agent/verifyl1` (worktree verifyl1). Fixes 1 to 7 applied below on the amended fork commit.

Tags: V = command output seen in this run, S = existing record (named), U = not checked, I = inferred.

## Claim (one)

On upstream main `4c5eb09ce`, one scenario (a Barbarian that fights the nearest monster, three `World::arrive` level changes at ticks 250, 500, 750: Cold Plains, Stony Field, Blood Moor, starting in Blood Moor, 1000 ticks) run in five separate processes at once gives byte-equal per-tick state hashes, and a run on another seed gives a different stream. The hash function and command chooser are `tests/game/test_world_determinism.cpp`'s, copied unchanged. No engine code changes.

## What the change is

- One new file `tests/game/test_world_determinism_procs.cpp` (273 lines; `// test-links: game`; picked up by the tests glob, no CMake edit). With no argument it starts six copies of itself through `popen` (`--stream <seed>`; five on seed 4660, one control on 4661), starts all before reading any so they run at once, keeps only the `@ ` lines of each child's stdout (the engine's own log lines share stdout and carry times), and checks: every child exited 0; 1000 tick lines, 3 level-change lines, more than 500 distinct states, monsters present; the five streams equal; the control differs. It names the first differing output line. It skips (77) when the game data is missing, like its sibling.
- Fork branch `ladder1/determinism-tests`, one commit `3a31159313302ffd001f3ad5c2ad6bd1dfcbd919` on upstream main `4c5eb09ce` (amended after the verifier from `ec6fec56db`; authored and committed as the owner's account, no trailers, 3-line body; the `Agent: Claude Code` line goes in the PR body only). Force-with-lease pushed to the fork's private remote only.

## Commands and outputs (V, worker host, 2026-12-23; Release, `-O3`, ASLR on: `randomize_va_space` = 2)

Build (load average 32 to 37 on the host, `nice -n 19`, `ninja -j2`, the first full build 11 min 25 s):
`cmake -S . -B ../build-ladder1 -G Ninja -DCMAKE_BUILD_TYPE=Release && ninja -j2 test_world_determinism_procs test_world_determinism`

Own test and the maintainer's, through ctest (D2_MPQ_DIR set to the lab data dir):
```
1/2 Test #632: test_world_determinism ...........   Passed    2.41 sec
2/2 Test #633: test_world_determinism_procs .....   Passed    2.95 sec
100% tests passed out of 2
1000 ticks, 747 distinct states, 3 level changes, 5 processes
world determinism across 5 processes: ok
```
Digests, sha256 of the 1004 `@ ` lines of each stream (five same-seed processes plus the control, all running at once; 3 rounds on the first build, 1 round on the final binary; the tick lines are `@ <tick> <16 hex>`):

| Stream | sha256 |
|---|---|
| seed 4660, process 1 to 5 (all five, every round) | `ca7fa246a797176e52c67684cacbf135bab7042a107ab570b909ad119b4d28ee` |
| seed 4661 (control) | `7c94f1a5d44d16b76ab880779552efbfe64dbbe7b3db9da9c8cca1c5ff30efe2` |

Static checks on the fork branch: `python3 tools/pr_guard.py upstream/main HEAD` = `0 FAIL, 0 WARN`; `clang-tidy -p <build> tests/game/test_world_determinism_procs.cpp` = 0 diagnostics (it found an unused include and the presubmit short-name rule found `to`/`at`; both fixed); `tools/presubmit.py --quick --base upstream/main` = 0 FAIL, 3 WARN: `data-gating` (answered below), `build` and `gcc` skipped by `--quick` (the full presubmit was not run: it needs the whole-repo build; U).

## Mutants (V): the test must fail when determinism is broken

Each mutant is one line inserted at the top of `World::tick` (`components/game/world/tick.cpp`) in the scratch build, then reverted (`git checkout`); the tree is clean after. Both the new test and the maintainer's in-process two-run test were run on each.

| Mutant | New test (5 processes) | Maintainer's two-run test |
|---|---|---|
| a. wall clock: `rng.low += steady_clock::now().time_since_epoch().count() & 0xff` | KILLED, "process 1 differs from process 0 at output line 0", exit 1 | killed ("the state differs at tick 0") |
| b. unseeded RNG: `static std::random_device rd; rng.high ^= rd() & 0xff` | KILLED, same message, exit 1 | killed |
| c. address-dependent: `rng.low ^= uintptr_t(level) >> 4` (the order of a pointer-keyed map in miniature) | KILLED, same message, exit 1 | NOT killed ("world determinism: ok, 750 ticks alike", exit 0) |

Mutant c is the reason for the PR: the address of a `Level` is the same in both runs of one process, so only separate processes (with ASLR) see it. Real candidates exist: `std::map<const Level*, ...>` in `components/game/gamedata/gamedata.cpp:1294-1296`, `std::unordered_map<const Level*, ...>` in `components/game/world.hpp:541` and `roof_pops.hpp:42` (V, read; none of them is shown to reach the hash today, only that no run differed).

## Limits (honest)

- One host, one compiler (GCC, Release), one OS (Linux). The `_popen` path and the Windows quoting line (`cmd.exe` drops the outer quotes) were NOT run on Windows or macOS (U; the verifier read the quoting as correct). CI has no game files: there it only checks that the six children start and skip; the comparison runs only where the data is (one Linux host so far). A failed `popen` is reported as a failure; the failure message now prints the exit code (`WEXITSTATUS`).
- A clock read that changes slower than a run (minute, day parity) is caught by neither this test nor the maintainer's: all five processes start together and see the same value (verifier mutants m4, m4m, V).
- The launch command is built from `argv[0]`: a build path containing `$`, a backtick, `"` or `%` breaks it (noted in the test's header comment).
- The verifier's new mutants (late level-build thread, pointer-keyed map over the Levels, uninitialised malloc) were killed by the in-process test as well; only mutant c (a value derived from an address) separates the two tests.
- The hash covers only what `test_world_determinism`'s `state_hash` covers: rng, players (id, seed, position, item count), monsters, missiles, ground items. Not items' contents, quests, NPCs, automap, mercs, pets, saves. Identity of the hash is not identity of the world.
- 1000 ticks (40 s of game time), one class (Barbarian), one seed pair; levels are reached by `arrive()` at fixed ticks, not by walking through warps. Same binary in all processes; no claim across hosts, compilers or build types. Debug and sanitizer builds not run (U).
- ASLR was on (2) for these runs; with it off, the pointer-order class is not exercised (I), as in the maintainer's own test.
- The three mutants are scratch edits, not part of the PR. A mutant in a container order that only some seeds expose is not shown (U).
- Whole upstream suite not run (560-plus tests); only the two determinism tests, `pr_guard`, `clang-tidy` of the new file and `presubmit --quick`. CI is the full run.
- Earlier same-method evidence: `docs/probes/sr-p1a-kill-test-2026-12-17.md` (S), which ran a scratch probe on an older main with a Barbarian and 4 rounds; this PR makes it a committed test.

## Process-launch and review notes (for the PR body)

- upstream `AGENTS.md` asks that a change adding a process launch say so: this test launches itself (six `popen` children, no network, no other binary); it needs the maintainer's `security-reviewed` label.
- presubmit `data-gating` WARN: the test reads game data but the claim (a run equals itself) does not depend on 1.14d tables, so it is not gated on `data->patched`; it uses the same data and skip rule as `test_world_determinism`.
- No decompiled code, game data or addresses of game.exe in the change.

## What the verifier attacked (done; findings 1 to 7 of the report are applied)

The list below was the brief to the verifier.

1. Does the control really prove the seed reaches the hash (try seed 4660 vs 4661 with only the character rng changed, as P1a's trap showed)? Here the same seed goes to `load_game_data` and the character rng.
2. Do five children really overlap (watch `ps` during a run; the test starts all before reading any, and a child's output is under 64 KB pipe size per line batch, so reading in order cannot deadlock them: 1004 short lines plus log lines; check log volume at the limit).
3. Child log lines on stdout: only `@ ` lines are compared; confirm no `@ ` text can come from the engine.
4. A second class of mutant: a thread that finishes late (level build) and a pointer-keyed map iteration actually reaching the hash.
5. Windows quoting and `_popen` (U) and a path with spaces in `argv[0]`.

## PR body draft

> **What.** Adds `tests/game/test_world_determinism_procs.cpp`: the multi-process form of `test_world_determinism`. The same scenario (a Barbarian fighting the nearest monster, three `World::arrive` level changes, 1000 ticks, that test's hash and command chooser unchanged) runs in five separate processes at once; the per-tick state hashes must be equal, and a run on another seed must differ. Tests only.
>
> **Why.** `docs/design/modding.md` 1.5 asks for two runs giving the same state hash. The in-process test cannot see a value derived from an address that repeats within one process: a `Level*` has the same address in both of its runs. Separate processes do (with ASLR). A line that mixes `uintptr_t(level)` into the rng passes the in-process test and fails this one.
>
> **Evidence.** Five processes: one sha256 for all five streams, `ca7fa246...d28ee`; control seed differs. Mutants on `World::tick`: wall clock, `std::random_device`, a pointer value; all three fail this test, the third passes the in-process test. Commands in the pack.
>
> **Limits.** One host and compiler; Linux only so far (the Windows `_popen` path is untested, and CI, having no game files, only runs the launch and the skip); a clock read that changes slower than a run (minute, day) is caught by neither test; the hash is the existing one (rng, players, monsters, missiles, ground items); 1000 ticks, one class. Process launch: the test runs itself with `popen` (AGENTS.md section 2; needs `security-reviewed`; a Coverity command-injection report on `argv[0]` is expected, the path is the test's own). Not a game.exe claim: the proof is determinism, not a differential.
>
> Agent: Claude Code

## Proof-bar exception (owner 2026-12-23)

For the 1.5 tooling ladder the proof is two-run identity plus N=5 parallel identical runs plus mutation tests, in place of a game.exe differential (`docs/contracts/upstream-pr.md`, first requirement). Recorded on the card `ladder1`.

posted: 2026-12-23 PR opened https://github.com/psi29a/d2decomped/pull/1238 (fork branch ladder1/determinism-tests, tip 76afc9b98b) owner go: standing go + owner relay 2026-12-23 (coordinator)
posted: 2026-12-23 CodeRabbit round on #1238: the two review comments fixed, pushed to the fork branch, replied and resolved; owner go: AskUserQuestion in the decomp lane session and his standing rule of the same day
