# PR candidate evidence pack: ladder PR 4, a headless runner owns the World and its tick

> status: POSTED as upstream #1309 (2026-12-26); CodeRabbit rounds 1 and 2 answered, head `2792478ac` (card pr4prep, 2026-12-25). Scope: [../upstream/pr4-scope-2026-12-24.md](../upstream/pr4-scope-2026-12-24.md) section 5. Plan: [upstream-1-5-scenario-runner-plan.md](upstream-1-5-scenario-runner-plan.md). Format follows [pr-ladder3-statehash-evidence-pack.md](pr-ladder3-statehash-evidence-pack.md). The PR is #1309 on the upstream repo, head on the user fork and the private remote. Two independent verifier passes ran (2026-12-25 READY AFTER NAMED FIXES; 2026-12-26 pass 2 CLEAN after small fixes); both sets of fixes are applied in `3e7532913` (below).

Tags: V = verified this session (command named), S = secondary, U = not verified.

- **Claim (one):** `tests: a headless runner owns the World and its tick, and setup operations are refused after tick 0`. A test-support library under `tests/runner/` (WorldSession, the Driver interface and `drive()`, eight setup operations, the seal) and the tests that prove it. Library and tests only: no engine edit, no JSON reader, no app tier, no game.exe claim.
- **Branch:** `ladder4-runner` in the private d2d fork checkout (worktree `wt-ladder4`), one commit `3e7532913` (amended after pass 2; the previous sha `a4140ca41` was replaced; on the private remote, V `git ls-remote` of the private remote) on upstream main `dcffb927d` (which contains #1245, V: `git merge-base --is-ancestor`). Author and committer `shatteredeagle` noreply, no trailer, 3-line body (V `git log -1`). V: the same `ls-remote` printed `3e7532913` after the forced push (the old `c30663555` was replaced; the branch was never posted); GitHub remotes not pushed.
- **Size:** 12 files, +1077 / -0 (V `git diff --shortstat upstream/main...HEAD`): `tests/runner/` 473 lines in 8 files (driver.{hpp,cpp}, scenario.hpp, setup.{hpp,cpp}, world_session.{hpp,cpp}, policies.hpp), tests 604 lines in 4 files (`test_runner_setup`, `test_runner_twice`, `test_runner_procs`, `test_runner_includes`). `tests/CMakeLists.txt` is not touched: each test names its sources with `// test-sources:` and `// test-includes: tests/runner`, so the tests pick the runner up by the existing glob. The d2d target cannot link it.
- **Ported from the fork (S, `git show scenario-runner:components/scenario/<f>`), rewritten on the C++ API:** `session.{hpp,cpp}` (WorldSession, seal), `driver.{hpp,cpp}` and the `drive()` loop of `runner.{hpp,cpp}`, the eight setup operations of `setup.cpp` (`rng_seed goto spawn give set_level set_stat set_points quest`), the include check and the runner test. Replaced: the fork digest and sha256 by `game::hash_state`, the event journal by `game::take_event_lines` (both PR 3, on main). Left out: JSON reader and `d2d.scenario/1`, CLI, `AppSession`/devctl driver, `merc object equip set_skill`, sha256 and the rounded column, the combat-journal event lines.
- **Moved:** the `debug` setters stay in `apps/d2d/devctl` (the runner's bodies make the same World calls; they are not moved or changed).

## Proof (V, build `build-l4`, GCC Release, upstream main + this commit, `taskset -c 0-3 nice -n 19`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null D2_MPQ_DIR=$HOME/d2d-lab/data`, each run through `tools/agentrun.sh`, from `build-l4/tests`)

| Check | Command | Result |
|---|---|---|
| Setup ops and seal | `./test_runner_setup` | exit 0, `runner setup operations and seal: ok`: all 8 ops read back (rng low word, 3 monsters whose MonStats row is `zombie1`, unidentified axe of quality 4, purse, level, its experience from Experience.txt and the refreshed panel, stat points and skill points with -1 left alone, both bytes of a quest word (0x0101), level id; a `Goto` with a cell lands at or next to it), 14 bad values refused and named (level, monster, monster row overflow, spawn count 0, item code, quality 0 and 9, stat, level 0 and past the table, goto with only x or only y, quest word, quest flags over 16 bits) and 3 bad scenario values (start level, difficulty 3; difficulty 2 read back) without counting as seal refusals, after the first tick all 8 ops throw `SealedError`, counted 8, `state_hash` (every section) and rng unchanged |
| Two runs | `./test_runner_twice` | exit 0, `two runs: 300 ticks, 300 distinct states, 2 event lines, most monsters 22, most missiles 3, most ground items 1`: second run on fresh GameData, clock origin 123457 ms vs 2400 ms, heap shifted by 64 allocations, hash with all 11 sections equal at every tick and event lines equal; "the hash moves" counts states without the header section (the header holds the tick); controls (every command one tick later, other rng seed, other map seed) each differ; `checkpoint_every` 7 and 0 equal the matching every-tick lines; a driver stopping with `orders()` false ends the run at that tick; a player index that is not in the game (1 or -1) is refused before the tick |
| Five processes | `./test_runner_procs`, 4 rounds | each exit 0 (`1002 ticks, 1002 distinct section states, 3 event lines, 3 runs, 5 processes`, `ok`): 5 processes started together plus a control seed; each runs the scenario on 3 start levels (Blood Moor, Cold Plains, Stony Field), 334 ticks each, a fresh session per run, one after another in the process; equal streams (hash, event digest, section digests); control differs |
| Includes | `./test_runner_includes` | exit 0, 8 files, no clock, thread, socket or SDL include (the check covers `tests/runner` only) |
| Nothing else moved | `./test_world_determinism`, `./test_state_hash`, `./test_state_hash_procs` | all exit 0 and unchanged: `world determinism: ok, 750 ticks alike`; `state hash across 5 processes: ok` |
| pr_guard | `python3 tools/pr_guard.py upstream/main HEAD` | `0 FAIL, 0 WARN` (V, re-run on `3e7532913` after the last edit; the first run found the include test's `main` without try/catch, fixed before the commit was pushed) |
| Local lint | `python3 tools/presubmit.py --quick --build build-l4` (on `3e7532913`, clean tree) | V: 1 FAIL, 17 WARN. The FAIL is `gcc` on `tests/test_d2s.cpp:468` (`-Werror=array-bounds`, a file this PR does not touch, a GCC 16 finding; the `ui.cpp` one of the worker host's run did not show here). short-names, sorted, whitespace, attribution and clang-tidy (7 TUs) are ok. WARNs: 11 `new-state` (members of the test-only `Scenario`, `Checkpoint` and `WorldSession`; each lives for one run or one session, nothing outlives it, so no reset applies) and 6 `data-gating` (the pattern matches `mpq` in `D2_MPQ_DIR` and `d2data.mpq`; the tests read no 1.14d-only value and skip without game data, `D2D_TEST_SKIPPED`) |

## Limits (go into the PR body)

1. **No level change inside a run.** The runner's level changes are the `goto` and start level before tick 0. A change during play needs a command that takes a waypoint or a door; none is in the tests. The five-process test therefore runs three start levels one after another, not one run with three hops as `test_state_hash_procs` does (that test is unchanged and still covers hops with the same hash).
2. **The event log is thin**, as in PR 3: only the 15 to 16 `ev::Event` kinds the players are told; the 300-tick run has 2 lines, the 1002-tick runs 3. Kills and drops show in the hash, not in the log. The title says what is run.
3. **Death counter.** `deaths_started` is process-wide (scope doc U6). The hash writes the death sequence relative to it (PR 3), so runs one after another in a process agree: `test_runner_twice` and `test_runner_procs` run several sessions per process and pass (V). Two sessions ticked interleaved in one process are not tested and may differ; no engine edit was made (CodeRabbit thread on #1245 stays with the maintainer).
4. **Setup op bodies embed game rules** (`set_level` reads the experience table, `give` rolls through `Loot::put`, `spawn` through `make_monster`). The tests read the state back; they do not claim the values match game.exe.
5. **Placement and naming** (`tests/runner`, `WorldSession`, the Driver abstraction before a second consumer) are a guess at the maintainer's taste (U). The tests drive the runner through their own `Driver` subclasses (`Watch`, `Printer`), which call the shared `fight_nearest`. The verifier asked for a test of a scripted-command driver or its removal: the PR has no `ScriptDriver`, `PolicyDriver`, `run()` or `Scenario::commands`; timed commands come with the PR that needs them.
6. **The seal is on `WorldSession::apply_setup`.** It refuses the eight setup operations once the first tick has run, counts the refusal and changes nothing. It does not refuse changes made through `WorldSession::world()`, which stays mutable for tests (a test can still edit the World after tick 0), nor a direct call of `detail::apply_setup_op` (not for tests to call). `wait_for_level_builds` is a process-wide flag set by the session and never reset.
7. One host, GCC Release, Linux; other compilers and the full `ctest` not run here (U). Scenario reach: a Barbarian in Act 1, 300 to 1002 ticks. The `fallen shaman` is the missile source in the two-run test (3 missiles at the most).

## PR body draft (not posted)

Title: `tests: a headless runner owns the World and its tick, and setup operations are refused after tick 0`

> Modding plan 1.5 asks for scenarios as C++ tests first. This adds a small test-support library under `tests/runner/`: `WorldSession` builds the GameData and the World and owns `World::tick` with explicit times (no clock), `Driver` (what an outside program is to the runner: orders before a tick, observe after) and the `drive()` loop over it, and eight setup operations (`rng_seed goto spawn give set_level set_stat set_points quest`) that are legal only before the first tick: afterwards they throw `SealedError`. The library is linked by tests only, so setup operations exist nowhere in play. The state hash and the event lines are `game::hash_state` and `take_event_lines` from #1245. No engine change; `tests/CMakeLists.txt` is not touched (the tests use `test-sources`).
>
> Tests: `test_runner_setup` (every operation read back, bad values refused, the seal), `test_runner_twice` (the scenario twice in one process on fresh game data, the clock origin moved and the heap shifted: the 11-section hash and the event lines equal at every tick; a command one tick later, another rng seed and another map seed each differ; a missile, monsters and a ground item are there), `test_runner_procs` (five processes started together on 1002 ticks over three start levels, equal; a control seed differs), `test_runner_includes` (the runner has no clock, thread, socket or SDL include).
>
> Limits: no level change inside a run (the level is set before tick 0); the event log is the thin one of #1245; two sessions interleaved in one process are not tested (the death counter is process-wide); the setup operations call the same World functions as the `debug` verbs in devctl, which stay where they are; setup values are not compared with game.exe. The seal is on `WorldSession::apply_setup`: it refuses the eight setup operations after the first tick, but `world()` stays mutable for tests, so a test can still change the World directly; it is a guard against a setup call in the wrong place, not a lock. One host, GCC Release.
>
> Agent: Claude Code

## Gates (docs/contracts/upstream-pr.md)

| Gate | State |
|---|---|
| Differential proof against game.exe | Ladder exception, recorded per card: PR4 adds a test-only library and tests, claims nothing about game.exe, and changes no behaviour at defaults; the proof is two identical runs in one process plus the five-process test, and test_runner_setup for the seal. |
| pr_guard clean | V, 0 FAIL, 0 WARN |
| One claim per PR | yes |
| Nothing else moved | V: the three PR 3 tests ok; presubmit not completed (see above); no engine file in the diff (V `git diff --stat`) |
| Independent verifier (Opus, singly) | pass 1 2026-12-25: READY AFTER NAMED FIXES; pass 2 2026-12-26 (on `a4140ca41`): CLEAN for the claim, three surviving mutations and small text and validation fixes, all applied in `3e7532913` (V: the verifier's own report). A third pass on `3e7532913` is not run |
| Limits in the body | yes |
| No test cheats | the scenario inputs are setup operations before tick 0; no write after the first tick |

## Mutation proof (V, after the verifiers; the new rows were run in this session on `wt-ladder4` and reverted; each mutation applied to the source in `wt-ladder4`, test rebuilt and run, then reverted, never committed)

| Mutation | Test that kills it |
|---|---|
| spawn takes row + 1 (wrong monster kind) | `test_runner_setup`: "the three new ones are zombie1 (the MonStats row)" |
| `give` ignores the quality | `test_runner_setup`: "the asked quality (4)" |
| `goto` ignores x and y | `test_runner_setup`: "goto with a cell: arrived at or next to (40, 30)" |
| a sealed call still applies `RngSeed` | `test_runner_setup`: state hash / rng unchanged, no section changed |
| a sealed call still applies `Spawn` | `test_runner_setup`: same two checks |
| hash reduced to the header section | `test_runner_twice`: "the hash moves" (and the controls) fail |
| quest drops the high byte | `test_runner_setup`: "both bytes of the 16-bit word (0x0101)" |
| `set_points` writes -1 to the skill points | `test_runner_setup`: "-1 leaves the skill points as they were" |
| `set_level` skips the panel refresh | `test_runner_setup`: "the panel was refreshed" |
| goto accepts x without y | `test_runner_setup`: "goto with x but no y is refused" |
| spawn count, item quality, level range, difficulty not validated (one mutation each) | `test_runner_setup`: the refusal check for that value |
| `drive()` marks no last checkpoint; `checkpoint_every` 0 reaches a modulo by zero | `test_runner_twice`: "checkpoint_every 7 / 0" (the second dies with SIGFPE) |
| `orders()` false ignored | `test_runner_twice`: "orders() false: the run stops before that tick" |
| negative player index not checked | survives: equivalent, the `size_t` comparison already refuses it |
| seal off, seal one tick late, `set_level` leaves the experience, extra rng draw before tick 1 (also when pid is odd), hash start 0 instead of t0 | killed in the verifier's run (V, by the verifier, on `c30663555`; the tests those mutations hit were not changed); not re-run here |
| `wait_for_level_builds = false` | only `test_runner_procs` catches it (verifier); `test_runner_twice` passes: the twice test does not guard the level-build seam |
| hash without the monsters section | passes both: these tests are equality tests, not hash-coverage tests (that is PR 3's `test_state_hash`) |

**PROOF: incomplete.** Runner tests (the four runner tests, `test_world_determinism`, `test_state_hash`, `test_state_hash_procs`) were re-run on `3e7532913`: all exit 0 (V). Open: owner go to post, full `ctest` on the worker host (being run by someone else on the previous sha, not on `3e7532913`), the whole `presubmit` without `--quick`, posting order (one open PR per topic bundle; #1245 is merged). Not run on this box: `tools/preflight-local.sh` and the leak scan of this doc (see the card report).

**Commands (not run):** `git -C <wt-ladder4> push <the user GitHub fork remote> ladder4-runner`; `gh pr create -R psi29a/d2decomped --head shatteredeagle:ladder4-runner --title "<title above>" --body-file <the draft above>`.

Re-run checklist (worker host, nice 19): `cmake -S . -B build-l4 -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON`, `ninja -C build-l4 test_runner_setup test_runner_twice test_runner_procs test_runner_includes test_world_determinism test_state_hash test_state_hash_procs`, then each from `build-l4/tests` with `D2_MPQ_DIR` set.

## Posted state and CodeRabbit round 1 (2026-12-26)

- **#1309 POSTED** at `3e7532913`. CodeRabbit left 10 inline comments (all Minor except one Major) and a summary (merge risk moderate). No human comment, no steward label.
- **Round 1 fix:** one commit amended, head now `ce5bb1138` on upstream main `dcffb927d` (V `git ls-remote` on the private remote and the user fork), diff `12 files changed, 1140 insertions` before the round; tests only, still no engine edit.
- **All 10 fixed, none declined:** drive() uses session ticks for callbacks and labels and ends on a checkpoint after an early stop; give refuses a drop that lands on another level and applies `identified` both ways; goto refuses cells outside the map; set_points refuses negatives other than -1; quest words 1 to 6 run the debug verb's join and chain; the character's expansion flag follows the scenario; the World clock starts at the origin before enter(); the seal latches before the first tick. Tests added for each (V).
- **Found while fixing:** an origin of 0 hashes differently from other origins (0 reads as unset in some World times, U); origins 40 and 999 match 2400 (V). The Scenario comment says to keep the origin above 0.
- **Re-run on `ce5bb1138` (V):** the four runner tests, `test_world_determinism`, `test_state_hash`, `test_state_hash_procs` exit 0; `pr_guard` 0 FAIL, 0 WARN; `presubmit --quick` 1 FAIL (the known GCC 16 `test_d2s.cpp` one), 17 WARN as before.
- Threads were answered, not resolved (CodeRabbit resolves fixed ones; the lead resolves later).

## CodeRabbit round 2 (2026-12-26)

- The owner's Update-branch merge commit `bedbc6e14` sits under our head, so the round-2 fix is one new commit, `2792478ac` (plain push, no force; V `git ls-remote` on the private remote and the user fork). Tests only, no engine edit.
- **Five threads, all fixed, none declined:** (1, 2) the rule checks that need no game table (seal, early stop, advanced session, invalid player, scenario values) run on made-up data in the new `test_runner_rules` through a test-only `WorldSession` constructor, so CI runs them without MPQs (V: run with no data directory, exit 0); `test_runner_setup` and `test_runner_twice` keep the real-data checks and still skip without data. (3) `give` refuses a code with no `item_info` flippy row before `Loot::put`, so a refused call draws nothing from the spawn rng. (4) `give` rebuilds the ground label and colour after the identified override, both ways. (5) `hero_class` outside 0 to 6 is a `ScenarioError` before any data loads.
- **Mutation proof (V):** each fix removed in place fails its test (item_info check: "a refused give leaves the spawn rng where it was"; label rebuild: two `test_runner_setup` checks; hero_class check: `test_runner_rules`), then restored.
- **Re-run on `2792478ac` (V):** the four runner tests plus `test_runner_rules`, `test_world_determinism`, `test_state_hash`, `test_state_hash_procs` exit 0; `pr_guard` 0 FAIL, 0 WARN; `presubmit --quick` 1 FAIL (the known GCC 16 `test_d2s.cpp` one).
- Replies posted on the five threads; not resolved.

## CodeRabbit round 3 (2026-12-26)

- One new tests-and-fixes commit, head `505dd2b0c`, on top of `2792478ac` (which sits on the owner's merge `bedbc6e14`); plain push, no force. Three threads, all fixed, none declined.
- **JDhWp:** the MPQ-free `test_runner_rules` now also covers `give` quality 0, 9 and -1, `set_points` below -1 for both stat and skill, quest flags -1 and 0x10000, and quest word -1 and 1000. Each is refused with `ScenarioError`, the state hash is unchanged and the session stays open.
- **JHZyx:** `setup.cpp` returns early for a `give` of "gld", so the gold pile keeps its "<amount> Gold" label. Test: the gold pile keeps its label.
- **JHZy1:** the test-only constructor in `tests/runner/world_session.cpp` sets the header class, name and hardcore flag from the scenario. Test: a hardcore class 2 'Pally' scenario gives a matching live header, and a softcore one is not hardcore.
- **Mutation proof (V):** each fix reverted makes its new check fail. A first quality mutation passed only because the test data has no 'hax' code; the fixture was fixed, then the mutation was re-applied and failed.
- **Re-run on `505dd2b0c` (V):** with game data (`D2_MPQ_DIR`) `test_runner_setup`, `test_runner_twice`, `test_runner_procs`, `test_runner_includes`, `test_runner_rules`, `test_world_determinism`, `test_state_hash` and `test_state_hash_procs` pass; `test_runner_rules` also passes with a nonexistent data directory. `python3 tools/pr_guard.py upstream/main HEAD` 0 FAIL, 0 WARN. `python3 tools/presubmit.py --quick` 0 FAIL, 27 WARN; that mode skips build and ctest, so it does not exercise the known GCC 16 `test_d2s.cpp:468` FAIL.
- Replies posted on all three threads; none resolved (CodeRabbit resolves).

merged: 2026-12-27 11:11Z, upstream PR https://github.com/psi29a/d2decomped/pull/1309 merged by the maintainer, merge commit bdf07cea9; merged as posted plus follow-up commits for CodeRabbit rounds 1-4 (our last head 298299220, CI green, last commit a tests-only #include fix), no human comments; CodeRabbit thread JDhWs stayed open, moot.
