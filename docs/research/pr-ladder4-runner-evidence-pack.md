# PR candidate evidence pack: ladder PR 4, a headless runner owns the World and its tick

> status: local candidate, UNPOSTED (card pr4prep, 2026-12-25). Scope: [../upstream/pr4-scope-2026-12-24.md](../upstream/pr4-scope-2026-12-24.md) section 5. Plan: [upstream-1-5-scenario-runner-plan.md](upstream-1-5-scenario-runner-plan.md). Format follows [pr-ladder3-statehash-evidence-pack.md](pr-ladder3-statehash-evidence-pack.md). Nothing is pushed to GitHub or posted; the branch is on the private remote only. An independent verifier ran 2026-12-25 (READY AFTER NAMED FIXES); its fixes are applied in `a4140ca41` (below).

Tags: V = verified this session (command named), S = secondary, U = not verified.

- **Claim (one):** `tests: a headless runner owns the World and its tick, and setup operations are refused after tick 0`. A test-support library under `tests/runner/` (WorldSession, the Driver interface and `drive()`, eight setup operations, the seal) and the tests that prove it. Library and tests only: no engine edit, no JSON reader, no app tier, no game.exe claim.
- **Branch:** `ladder4-runner` in the private d2d fork checkout (worktree `wt-ladder4`), one commit `a4140ca41` (amended after the verifier; on the private remote, V `git ls-remote` of the private remote) on upstream main `dcffb927d` (which contains #1245, V: `git merge-base --is-ancestor`). Author and committer `shatteredeagle` noreply, no trailer, 3-line body (V `git log -1`). V: the same `ls-remote` printed `a4140ca41` after the forced push (the old `c30663555` was replaced; the branch was never posted); GitHub remotes not pushed.
- **Size:** 12 files, +969 / -0 (V `git diff --shortstat upstream/main...HEAD`): `tests/runner/` 439 lines in 8 files (driver.{hpp,cpp}, scenario.hpp, setup.{hpp,cpp}, world_session.{hpp,cpp}, policies.hpp), tests 530 lines in 4 files (`test_runner_setup`, `test_runner_twice`, `test_runner_procs`, `test_runner_includes`). `tests/CMakeLists.txt` is not touched: each test names its sources with `// test-sources:` and `// test-includes: tests/runner`, so the tests pick the runner up by the existing glob. The d2d target cannot link it.
- **Ported from the fork (S, `git show scenario-runner:components/scenario/<f>`), rewritten on the C++ API:** `session.{hpp,cpp}` (WorldSession, seal), `driver.{hpp,cpp}` and the `drive()`/`run()` loop of `runner.{hpp,cpp}`, the eight setup operations of `setup.cpp` (`rng_seed goto spawn give set_level set_stat set_points quest`), the include check and the runner test. Replaced: the fork digest and sha256 by `game::hash_state`, the event journal by `game::take_event_lines` (both PR 3, on main). Left out: JSON reader and `d2d.scenario/1`, CLI, `AppSession`/devctl driver, `merc object equip set_skill`, sha256 and the rounded column, the combat-journal event lines.
- **Moved:** the `debug` setters stay in `apps/d2d/devctl` (the runner's bodies make the same World calls; they are not moved or changed).

## Proof (V, build `build-l4`, GCC Release, upstream main + this commit, `taskset -c 0-3 nice -n 19`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null D2_MPQ_DIR=$HOME/d2d-lab/data`, each run through `tools/agentrun.sh`, from `build-l4/tests`)

| Check | Command | Result |
|---|---|---|
| Setup ops and seal | `./test_runner_setup` | exit 0, `runner setup operations and seal: ok`: all 8 ops read back (rng low word, 3 monsters whose MonStats row is `zombie1`, unidentified axe of quality 4, purse, level and its experience from Experience.txt, points with -1 left alone, quest word, level id; a `Goto` with a cell lands at or next to it), 5 bad values refused (level, monster, item, stat, quest word) without counting as seal refusals, after the first tick all 8 ops throw `SealedError`, counted 8, `state_hash` (every section) and rng unchanged |
| Two runs | `./test_runner_twice` | exit 0, `two runs: 300 ticks, 300 distinct states, 2 event lines, most monsters 22, most missiles 3, most ground items 1`: second run on fresh GameData, clock origin 123457 ms vs 2400 ms, heap shifted by 64 allocations, hash with all 11 sections equal at every tick and event lines equal; "the hash moves" counts states without the header section (the header holds the tick); controls (every command one tick later, other rng seed, other map seed) each differ |
| Five processes | `./test_runner_procs`, 4 rounds | each exit 0 (`1002 ticks, 1002 distinct section states, 3 event lines, 3 runs, 5 processes`, `ok`): 5 processes started together plus a control seed; each runs the scenario on 3 start levels (Blood Moor, Cold Plains, Stony Field), 334 ticks each, a fresh session per run, one after another in the process; equal streams (hash, event digest, section digests); control differs |
| Includes | `./test_runner_includes` | exit 0, 8 files, no clock, thread, socket or SDL include (the check covers `tests/runner` only) |
| Nothing else moved | `./test_world_determinism`, `./test_state_hash`, `./test_state_hash_procs` | all exit 0 and unchanged: `world determinism: ok, 750 ticks alike`; `state hash across 5 processes: ok` |
| pr_guard | `python3 tools/pr_guard.py upstream/main HEAD` | `0 FAIL, 0 WARN` (V, re-run on `a4140ca41`; the first run found the include test's `main` without try/catch, fixed before the commit was pushed) |
| Local lint | `python3 tools/presubmit.py --quick --build build-l4` | not completed: it compiles every test target (about 1100) with the CI flags; after 25 minutes at `taskset -c 0-3 nice -n 19` on the loaded box about 440 objects were built and the 1800 s limit was reached, so it was stopped (U). Needs the worker host (night window) |

## Limits (go into the PR body)

1. **No level change inside a run.** The runner's level changes are the `goto` and start level before tick 0. A change during play needs a command that takes a waypoint or a door; none is in the tests. The five-process test therefore runs three start levels one after another, not one run with three hops as `test_state_hash_procs` does (that test is unchanged and still covers hops with the same hash).
2. **The event log is thin**, as in PR 3: only the 15 to 16 `ev::Event` kinds the players are told; the 300-tick run has 2 lines, the 1002-tick runs 3. Kills and drops show in the hash, not in the log. The title says what is run.
3. **Death counter.** `deaths_started` is process-wide (scope doc U6). The hash writes the death sequence relative to it (PR 3), so runs one after another in a process agree: `test_runner_twice` and `test_runner_procs` run several sessions per process and pass (V). Two sessions ticked interleaved in one process are not tested and may differ; no engine edit was made (CodeRabbit thread on #1245 stays with the maintainer).
4. **Setup op bodies embed game rules** (`set_level` reads the experience table, `give` rolls through `Loot::put`, `spawn` through `make_monster`). The tests read the state back; they do not claim the values match game.exe.
5. **Placement and naming** (`tests/runner`, `WorldSession`, the Driver abstraction before a second consumer) are a guess at the maintainer's taste (U). The tests drive the runner through their own `Driver` subclasses (`Watch`, `Printer`), which call the shared `fight_nearest`. The verifier asked for a test of a scripted-command driver or its removal: the PR has no `ScriptDriver`, `PolicyDriver`, `run()` or `Scenario::commands`; timed commands come with the PR that needs them.
7. **The seal is on `WorldSession::apply_setup`.** `apply_setup_op` is in `detail`, but `WorldSession::world()` stays mutable for tests, so a test can change the World without the seal. `wait_for_level_builds` is a process-wide flag set by the session and never reset.
6. One host, GCC Release, Linux; other compilers and the full `ctest` not run here (U). Scenario reach: a Barbarian in Act 1, 300 to 1002 ticks. The `fallen shaman` is the missile source in the two-run test (3 missiles at the most).

## PR body draft (not posted)

Title: `tests: a headless runner owns the World and its tick, and setup operations are refused after tick 0`

> Modding plan 1.5 asks for scenarios as C++ tests first. This adds a small test-support library under `tests/runner/`: `WorldSession` builds the GameData and the World and owns `World::tick` with explicit times (no clock), `Driver` (what an outside program is to the runner: orders before a tick, observe after) and the `drive()` loop over it, and eight setup operations (`rng_seed goto spawn give set_level set_stat set_points quest`) that are legal only before the first tick: afterwards they throw `SealedError`. The library is linked by tests only, so setup operations exist nowhere in play. The state hash and the event lines are `game::hash_state` and `take_event_lines` from #1245. No engine change; `tests/CMakeLists.txt` is not touched (the tests use `test-sources`).
>
> Tests: `test_runner_setup` (every operation read back, bad values refused, the seal), `test_runner_twice` (the scenario twice in one process on fresh game data, the clock origin moved and the heap shifted: the 11-section hash and the event lines equal at every tick; a command one tick later, another rng seed and another map seed each differ; a missile, monsters and a ground item are there), `test_runner_procs` (five processes started together on 1002 ticks over three start levels, equal; a control seed differs), `test_runner_includes` (the runner has no clock, thread, socket or SDL include).
>
> Limits: no level change inside a run (the level is set before tick 0); the event log is the thin one of #1245; two sessions interleaved in one process are not tested (the death counter is process-wide); the setup operations call the same World functions as the `debug` verbs in devctl, which stay where they are; setup values are not compared with game.exe. One host, GCC Release.
>
> Agent: Claude Code

## Gates (docs/contracts/upstream-pr.md)

| Gate | State |
|---|---|
| Differential proof against game.exe | the ladder exception (owner, relayed 2026-12-24 for PR 3) is not yet extended to PR 4: the scope doc asks for it, same conditions (no behaviour change at defaults, an independent behaviour-neutral check before any post). OPEN |
| pr_guard clean | V, 0 FAIL, 0 WARN |
| One claim per PR | yes |
| Nothing else moved | V: the three PR 3 tests ok; presubmit not completed (see above); no engine file in the diff (V `git diff --stat`) |
| Independent verifier (Opus, singly) | run 2026-12-25: READY AFTER NAMED FIXES; fixes applied in `a4140ca41`; a second pass on the fixed commit is not run |
| Limits in the body | yes |
| No test cheats | the scenario inputs are setup operations before tick 0; no write after the first tick |

## Mutation proof (V, after the verifier; each mutation applied to the source in `wt-ladder4`, test rebuilt and run, then reverted, never committed)

| Mutation | Test that kills it |
|---|---|
| spawn takes row + 1 (wrong monster kind) | `test_runner_setup`: "the three new ones are zombie1 (the MonStats row)" |
| `give` ignores the quality | `test_runner_setup`: "the asked quality (4)" |
| `goto` ignores x and y | `test_runner_setup`: "goto with a cell: arrived at or next to (40, 30)" |
| a sealed call still applies `RngSeed` | `test_runner_setup`: state hash / rng unchanged, no section changed |
| a sealed call still applies `Spawn` | `test_runner_setup`: same two checks |
| hash reduced to the header section | `test_runner_twice`: "the hash moves" (and the controls) fail |
| seal off, seal one tick late, `set_level` leaves the experience, extra rng draw before tick 1 (also when pid is odd), hash start 0 instead of t0 | killed in the verifier's run (V, by the verifier, on `c30663555`; the tests those mutations hit were not changed); not re-run here |
| `wait_for_level_builds = false` | only `test_runner_procs` catches it (verifier); `test_runner_twice` passes: the twice test does not guard the level-build seam |
| hash without the monsters section | passes both: these tests are equality tests, not hash-coverage tests (that is PR 3's `test_state_hash`) |

**PROOF: incomplete.** Open: owner go and the ladder exception for PR 4, a second verifier pass on `a4140ca41` (optional), full `ctest` and the whole `presubmit` (night window), posting order (one open PR per topic bundle; #1245 is merged). Not run on this box: `tools/preflight-local.sh` and the leak scan of this doc (see the card report).

**Commands (not run):** `git -C <wt-ladder4> push <the user GitHub fork remote> ladder4-runner`; `gh pr create -R psi29a/d2decomped --head shatteredeagle:ladder4-runner --title "<title above>" --body-file <the draft above>`.

Re-run checklist (worker host, nice 19): `cmake -S . -B build-l4 -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON`, `ninja -C build-l4 test_runner_setup test_runner_twice test_runner_procs test_runner_includes test_world_determinism test_state_hash test_state_hash_procs`, then each from `build-l4/tests` with `D2_MPQ_DIR` set.
