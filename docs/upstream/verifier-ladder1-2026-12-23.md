# Verifier report: upstream ladder PR1 (multi-process determinism test)

> status: verifier report, 2026-12-23 (card verifyl1). Independent adversarial pass under `docs/process/upstream-pr-standard.md` section 5 for `docs/research/pr-ladder1-determinism-tests-evidence-pack.md` (branch agent/ladder1). Subject: fork branch `ladder1/determinism-tests`, tip `ec6fec56db49f955edbbb833f771a21abb61fe1e`, one commit on upstream main `4c5eb09ce`, file `tests/game/test_world_determinism_procs.cpp`. The branch under test was not modified. Nothing was posted to GitHub.

Tags: V = run or read by this verifier in this pass (how stated), S = taken from the pack, U = not checked.



## Verdict

**GO WITH FIXES.** The test does what the pack says. Its code has no blocker: the children overlap, exit codes are checked, child stderr shows, the control seed reaches the hash, and 20 of 20 runs pass. The fixes are to the wording of the PR body and the pack. Two claims are wider than the evidence, and one limit is misleading. Fixes 1 to 3 should land before the go; 4 to 7 are optional.

## Setup (V)

- The binaries under test are the pack's own Release build of the branch tip (`ec6fec56d`, `-O3`, asserts kept: `tests/CMakeLists.txt` strips `-DNDEBUG` from the tests directory). ASLR was on (`randomize_va_space` = 2). The game data came from the lab data dir. Everything ran at `nice -n 19` through `tools/agentrun.sh verifyl1`, gated on host load <= 33.
- Mutant builds: each mutant was applied to one engine file in a separate throwaway fork worktree (`wt-verifyl1-scratch`, detached at the tip), compiled with that file's exact command from `compile_commands.json`, and relinked into a scratch `libgame_shared.so`. The unchanged test binaries loaded it through `LD_LIBRARY_PATH`, which overrides the binaries' RUNPATH; the children inherit it. The branch worktree and its build dir were not written to (`git status` clean, HEAD `ec6fec56d` afterwards). Every mutant was reverted right after its compile (`git checkout`, 0 changed files each time). The throwaway worktree is removed at the end.
- Baseline reproduced: the five same-seed streams hash to `ca7fa246…d28ee` and the control to `7c94f1a5…0efe2`, the pack's digests exactly. The new test passes and so does the maintainer's two-run test.

## Attacks and results

### 1. Does the control prove the seed reaches the hash? Yes, through the map seed (V)

A scratch copy of the test with an env override for the character rng only, built against the same libraries. Runs in `--stream` mode, `@ ` lines compared:

| data seed | character seed | stream | vs 4660/4660 |
|---|---|---|---|
| 4660 | 4660 | `ca7fa246…` | baseline |
| 4660 | 4661 | `ca7fa246…` | **identical** |
| 4661 | 4660 | `445782cc…` | differs at tick 0 |
| 4661 | 4661 | `7c94f1a5…` | differs at tick 0 |

The control holds: the seed passed to `load_game_data` (the map seed) changes the hash from tick 0. The character seed on its own does not, at least on data seed 4660. The comment in `stream()` says "the character's: it must reach the hash", which is only half true (finding 4). Also, `World::rng` starts from a fixed `0x2545f491` (`components/game/world.hpp:543`, read), so the World's own generator is never seeded from the test's seed.

### 2. Overlap, pipes, exit codes, stderr (V)

- Overlap: `ps` sampled every 0.25 s during a run showed 6 `--stream` children alive in 11 of 12 samples (the first sample came before the launch).
- Pipe volume: one child's stdout is 35,888 bytes (seed 4660; 1,191 lines, 1,004 of them `@ ` lines) and 35,453 bytes (4661), under the 64 KiB Linux pipe buffer. No child blocks on a full pipe while the parent reads child 0. Deadlock is impossible in any case: the children do not depend on each other and the parent reads every pipe to EOF in turn. If the engine's logging ever grew past 64 KiB, children 1 to 5 would stall until their turn. That would reduce the overlap but cannot hang the test.
- Exit codes: `pclose` status is checked for every child before any comparison. A crash or an `assert` abort in a child is non-zero and fails the test. Cosmetic: on POSIX the message prints the raw wait status (256 for exit 1), not `WEXITSTATUS` (finding 6).
- stderr: children inherit the parent's stderr. Their warnings showed in the parent's stderr during the runs, so nothing is hidden.
- `@ ` filter: the engine's log lines start with an ISO timestamp (`components/log/*.cpp`, read), and no engine source prints a line starting with `@` (grep of `components/`). A forged `@ ` line is not plausible.

### 3. New mutants (V; 3 rounds each, both tests)

Each is a one-line insertion (`D` = 3 of 3 rounds failed, `S` = 3 of 3 passed):

| # | Class | Insertion (file) | New test | In-process two-run test |
|---|---|---|---|---|
| m1 | late level-build thread reaches state | after `game_data->poll_levels()`: `rng.low ^= uint32_t(game_data->levels.size())` (world/tick.cpp) | **D** (first diff at lines 416, 1, 474) | D (tick 0) |
| m1s | level builds finish at a pid-dependent time, nothing else | top of `build_level`: `sleep_for((getpid() % 7) * 40 ms)` (gamedata/gamedata.cpp) | S | S |
| m2f | pointer-keyed `unordered_map` over `fight.monsters` (one vector), whole iteration order folded into rng | top of `World::tick` | S | S |
| m2b | pointer-keyed `unordered_map` over the built `Level`s (separate heap objects, some built on threads), iteration order folded into rng | top of `World::tick` | **D** (lines 318, 438, 251) | D (tick 0) |
| m3 | uninitialised `new uint64_t[4]` read | top of `World::tick` | not built: `-Werror=maybe-uninitialized` rejects it | — |
| m3b | uninitialised `malloc` word 1, hidden from the warning | top of `World::tick` | S | S |
| m3c | uninitialised `malloc` word 0, hidden from the warning | top of `World::tick` | **D** (line 0) | D (tick 0) |
| m4 | calendar day's parity XORed into the map seed in the loader | `load_game_world` (gamedata/gamedata_load.cpp) | S | S |
| m4m | the same with minute parity | `load_game_world` | S | S |

What the survivors mean:
- m1s, m2f and m3b look equivalent (I, reasoned, not proven by a run). m1s: build timing does not reach the hashed state, because a level is waited for when it is needed (`GameData::level`, read). m2f: with libstdc++'s identity `std::hash<T*>`, the bucket collisions among elements of one contiguous array depend only on the differences between their addresses, which do not change with the base address. m3b: glibc's `tcache_get` zeroes word 1 of the chunk it hands out. None of the three is a weakness of the test.
- m4 and m4m are real survivors. A read of a coarse clock (day, minute) gives the same value in five processes started together, and in two runs inside one process. Neither test can see that class (finding 3).
- No new mutant separates the two tests: everything the new test killed, the in-process test killed too. The pack's mutant c (the raw address value of `level`) is still the only demonstrated case that only the new test catches.

### 4. Windows `_popen` quoting (read, not run; U on Windows)

`_popen` runs `cmd.exe /c <command>`. The test builds `""<argv0>" --stream N"`. That string has four quote characters, so cmd's rule (more than two quotes, no `/s`) strips the first and last quote and runs `"<argv0>" --stream N`. That is correct, and it also works when the path has spaces. `_popen(..., "r")` opens in text mode, which turns the child's CRLF back into LF, so the line split works. Not covered: a `%` in the path (cmd expands it) or a `"` in the path. On POSIX, `popen` goes through `sh -c` with the path in double quotes, so a `$`, a backtick or a `"` in the build path would break the command or be expanded. Low risk for a build dir (finding 7). On a shared-library build, the children find their libraries the same way the parent does, through RUNPATH; that was checked on Linux only.

### 5. Flakiness (V)

20 consecutive runs of the unmodified test, load average 33 to 37 during the series: 20 of 20 exited 0. An earlier sampled run took about 3 s, as in the pack (timings for this series were not recorded).

### 6. How upstream will receive it (V read of upstream `AGENTS.md` and `tests/`; S/U where marked)

- Process launch: upstream `AGENTS.md` section 2 requires that a process launch be named in the PR and carry `security-reviewed`. The pack and the draft body say so. This is the first `popen` in upstream `tests/` (grep: the only hit is this file), so expect questions.
- Coverity (U, an expectation): the maintainer runs Coverity sweeps. A `popen` whose command is built from `argv[0]` is the usual pattern for an OS-command-injection report. Mention it in the body, or plan for an annotation.
- CI: upstream CI has no game files (upstream `AGENTS.md`: "CI has no game files, so its game tests skip"). On Windows and macOS CI will run the six-child launch and the SKIP path, and never the comparison. The pack's limit "CI will be the first run there" can be read as saying more than that (finding 2).
- Runtime: about 3 s and six processes. Under `ctest -jN` it occupies six cores without declaring them (`PROCESSORS`). Upstream sets no such property per test today (U), so this is low.
- House rules: `main` catches (pr_guard), asserts are kept in tests, and the seed comes in through `strtoul` without `arg_in`. The rule asks for bounds only on numbers that size a loop or an index, and the seed does neither, so this is fine.

## Findings (ranked)

1. **Medium: the "Why" paragraph and the pack overstate what only the new test catches.** The body says "The in-process test cannot see an order that follows a pointer". m2b (a pointer-keyed map over the `Level`s) and m1 (a late thread) are killed by the in-process test too, at tick 0, because its second run starts with levels already built. What only the new test catches, in every run so far, is a value derived from an address that repeats inside one process (mutant c). Recommendation: reword to "a value that follows an address, which repeats within one process (a `Level*` has the same address in both of its runs)". Keep mutant c as the example and drop the general "pointer order" claim, or add "some" to it.
2. **Medium: the CI limit is misleading.** CI has no game data, so on every platform only the launch and the SKIP path run. Recommendation: in Limits write "CI has no game files: there it only checks that the six children start and skip; the comparison runs only where the data is (one Linux host so far)".
3. **Medium: an undisclosed blind spot.** A read of a coarse clock (minute, day) survives both tests (m4, m4m). Recommendation: add to the pack's Limits and in one clause to the body: "a clock read that changes slower than a run (minute, day) is not caught: all five start together".
4. **Low: the comment about the character seed is inaccurate** (`stream()`, "it must reach the hash"). The character seed alone gave a stream identical to the baseline at data seed 4660. Recommendation: "the game data's seed reaches the hash from tick 0; the character's is passed too".
5. **Low: the pack's header still says the verifier pass has NOT run.** Recommendation: attach this report verbatim and update the header and the PROOF line.
6. **Low (optional):** print `WEXITSTATUS` on POSIX in the "process N failed" message.
7. **Low (optional):** note that a build path containing `$`, a backtick, `"` or `%` breaks the launch, or reject such a path with a clear message. Mention the expected Coverity report next to the `security-reviewed` note.

Not findings: deadlock (impossible, see 2), hidden child failures (none), a forged `@ ` line (no source), flakiness (20 of 20).

## Commands (V; the worker host)

- Baseline: `D2_MPQ_DIR=<data> nice -n 19 <build>/tests/test_world_determinism_procs`, then the same for `test_world_determinism`. Streams: `<bin> --stream 4660 | grep '^@ ' | sha256sum`.
- Overlap: `ps -eo etimes,stat,args | grep -c 'test_world_determinism_procs --stream'` every 0.25 s during a run.
- Flakiness: the test 20 times in a loop, exit codes counted.
- Mutants: a scratch script applies one insertion to the throwaway worktree, compiles that one file with its exact command from `compile_commands.json`, relinks `libgame_shared.so` from the build's other objects into a scratch dir and reverts the file. Then `LD_LIBRARY_PATH=<scratch> <both tests>`, 3 rounds. The scripts are not in this repo; they inserted only the lines quoted in the table.

## Cleanup

All processes ran under `tools/agentrun.sh verifyl1` with TTLs. The registry list for verifyl1 is empty after `tools/agentreap.sh verifyl1`. The throwaway fork worktree was removed. The branch under test is unchanged at `ec6fec56d`.
