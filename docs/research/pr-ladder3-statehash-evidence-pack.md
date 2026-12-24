# PR candidate evidence pack: ladder PR 3, d2d.statehash/1 (a wider state hash and event lines in tick order)

> status: local candidate, UNPOSTED, verifier NOT run (card pr3pack, TASK-75721, 2026-12-23). Plan: [upstream-1-5-scenario-runner-plan.md](upstream-1-5-scenario-runner-plan.md) section 3, row PR 3. Fork record of the original work: [../probes/sr-p3b-hashfix.md](../probes/sr-p3b-hashfix.md). Nothing is pushed to GitHub; the branch is on the private remote only. Independent of #1239 (PR 2): the branch is on upstream main, not on `ladder2-frame-clock`.

Tags: V = verified this session (command named), S = secondary, U = not verified.

- **Claim (one):** `game: d2d.statehash/1, a wider state hash with an event log in tick order`: a library (`components/game/state_hash.{hpp,cpp}`) that hashes the World's simulation state in 11 sections, and `take_event_lines`, a text line per `ev::Event` the players were told, in tick order. Library and tests; no game.exe claim (plan section 5, question 2: the contract's differential does not apply, the proof is the tests below).
- **Branch:** `ladder3-statehash` in the private d2d fork checkout (worktree `wt-ladder3`), one commit `7e4666910` on upstream main `4c5eb09ce`, author `shatteredeagle <26069301+shatteredeagle@users.noreply.github.com>`, no trailers. V: `git push <private remote> ladder3-statehash` then `git ls-remote` of it printed `7e46669108f3952dbab9f24d8d6a350307794ba0`. The GitHub remotes were not pushed to.
- **Size:** 9 files, +1961 / -1 (`git diff --stat 4c5eb09ce`): library 807 lines, tests 1142 lines, engine 12 lines (below).
- **Ported from the fork (S, sr-p3b-hashfix):** the field walk of `components/scenario/statehash.cpp`. Dropped for upstream: the sha256 column, the "rounded" column (his own function is already in his test), the debug split switches, the 16 `static_assert(sizeof)` guards (they would break his builds on every added member; named as a Limit instead), and the runner (PR 4).

## Engine changes (two, small, both found necessary by the tests)

| Change | Why | Risk |
|---|---|---|
| `game::wait_for_level_builds` (`gamedata.hpp`, `GameData::poll_levels`), default false | A level build that finishes "when its thread is done" is installed at a tick that depends on the wall clock; the wider hash sees it (finding 1). With the flag, pending builds are installed in id order at the next poll | Same name and meaning as the fork's lockstep switch in #855; a merge of #855 or PR 2 touching it needs a rebase (U, not checked against #1239's head). Default behaviour unchanged (V: `test_world_determinism` still `ok`) |
| `deaths_started_count()` (`ai.hpp`, `ai.cpp`) | `Monster::death_seq` and `Spawning::deaths_rung` are numbers from `deaths_started`, a process-wide counter never reset between games (S, the fork found it; V in code: `ai.cpp:365,422`). The hash writes them relative to it | read-only accessor |

`ev::Event` is NOT changed (the plan's U: not needed; `take_event_lines` visits the existing variant, a `static_assert` on `variant_size == 15` and a test case per alternative keep it in step).

## Findings the wider hash made (V), all in upstream main before this PR

1. **Five processes differ without the build seam.** `test_state_hash_procs` (before `wait_for_level_builds`): process 1 differed from process 0 at output line 296; per-section digests of two single runs differed in `levels` only (the set of installed levels, tick 295). Cause S: neighbour levels are built on threads and installed by `poll_levels` when done. The narrower hash of `test_world_determinism_procs` (PR 1) does not see it.
2. **A second World on the same GameData differs.** Before each run loaded its own GameData: two runs in one process differed at tick 22 in section `kept` (the neighbour town's NPC patrol timers, `other_npcs`): the first run installed neighbours as it went, the second found them installed. Cause S (same as 1, install time); not traced further (U). The in-process test now loads fresh data per run.
3. The fork's own finding, re-stated: the death counters above (S).

## Proof (V, build `build-l3`, GCC Release, upstream main + this commit, `nice -n 19`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null`, `D2_MPQ_DIR` = the worker host's game data)

| Check | Command | Result |
|---|---|---|
| Mutation cases | `./test_state_hash` | 548 cases over 11 sections, 0 failures. Each case changes one field of a live World (300 ticks of a Barbarian fighting in Blood Moor, plus a missile, a pet, a merc): the hash changes, only its own section changes, undone it is back |
| Order independence | same | the kept sets hash alike whatever order the levels were filled in |
| Two runs | same | 300 ticks, per-tick hash and event lines equal between run 1 (clock origin 2400 ms) and run 2 (origin 123457 ms, off the tick grid, heap shifted by 64 allocations), each on its own GameData; more than 250 distinct hashes in 300 ticks; another character seed differs from tick 1 |
| Event lines | same | every one of the 15 `ev::Event` alternatives has its own line with its fields, in the order said, lists emptied; two events of one kind differ by field |
| Five processes | `./test_state_hash_procs`, 3 rounds | each round: 5 processes at once + 1 control (another seed), 1000 ticks, 3 level changes by `arrive`, 1000 distinct states, equal streams (hash, event digest, 11 section digests per tick); control differs; `ok` 3 of 3 |
| Nothing else moved | `./test_world_determinism` | `world determinism: ok, 750 ticks alike` |
| Local lint | `tools/presubmit.py --quick --build build-l3` | 0 FAIL; WARN: siblings (unit kinds, net roles: the hash covers player, merc, pet and monster, not a second player's input path; the client/host split is not hashed separately), data-gating (the tests read game data without `patched`), docs-sync (no `.md`) |

## Residual risks and Limits (go into the PR body as limits, not choices)

- **Not covered (S, names carried from the fork's list and found in upstream main by grep, each not written by `hash_state`):** the 22 quest records of World after Act 1's six; `Missile::src`; `Monster::stats`, `::npc`, `::props`; the blows in `Hero::hit_records` (keys only); `Pet::seq` and `merc_seq` (pointers); `World::Player` talking, hostile_at, relations, body, raising, right_before, kept_left, kept_right, portal_pair, had_gidbinn, greeted, returning, store, tomes; `World::day`, doors_laid, wanted_near, objects_inited, greeted_with, group_last, announced; `Fight::area_seen`, `pending`; `Spawning::marker_records`. Nothing fails the build when a member is added to the World and not hashed (no size guards upstream): the mutation cases name what is hashed today.
- **The event log is thin.** Only what `World::players[].events` holds, 15 kinds. Kills and drops are not Events upstream, so the 300-tick run has 1 line and the 1000-tick run 4 (level changes). The log in tick order is proven for the formatter and for equality between runs, not for rich scenarios. A narrower title ("a wider state hash and event lines") is an option for the verifier.
- One host, one compiler (GCC Release, Linux); not built with clang, MSVC or on macOS here (CI would, U); cross-host identity is not claimed (floats by bit pattern, so a different libm could differ, U).
- Scenario reach: Blood Moor and two more levels, Act 1; a Barbarian; no shrine, chest, merc fight or death-heavy run; 1000 ticks.
- Equality holds with `wait_for_level_builds` set and fresh data per run (findings 1, 2); with it unset, two runs of a World on a normal build differ in the installed-level state by the clock.
- `levels` writes every installed level's NPC seeds and `nearby` order: it moves when a level is installed, so it is a function of the build seam.

## PR body draft (title and body for the later post; not posted)

Title: `game: d2d.statehash/1, a wider state hash with an event log in tick order`

> Modding plan 1.5 asks that two runs of a scenario give the same event log and state hash. `tests/game/test_world_determinism.cpp` hashes players, monsters, missiles, ground items and the rng. This adds `components/game/state_hash.{hpp,cpp}`: the same idea over more of the World (11 sections: header, rng, players, monsters, missiles, ground, objects, kept, spawn, game, levels), so a mismatch names the section, and `take_event_lines`, a line per `ev::Event` in tick order. Floats by bit pattern, times relative to the run's start, containers keyed by a pointer sorted by level id.
>
> Tests: `test_state_hash` (548 mutation cases: each hashed field changed changes the hash and only its section; two runs equal at every tick with the heap shifted and the clock origin moved; every event kind formatted) and `test_state_hash_procs` (five processes at once, 1000 ticks, three level changes, equal; another seed differs).
>
> Two small engine changes the tests needed: `wait_for_level_builds` (off by default; pending level builds are installed in id order instead of when their thread is done, which the wider hash showed to differ between processes) and `deaths_started_count()` (the hash writes the death sequence relative to a process-wide counter).
>
> Limits: the members not hashed yet are listed in `state_hash.hpp` (22 quest records after Act 1's six, parts of Player and World, pointers); nothing fails the build when a member is added and not hashed; the event log holds the 15 `ev::Event` kinds only (kills and drops are not events), so it is short in a fight; one host and compiler; a Barbarian in Act 1.
>
> Agent: Claude Code

## Gates (docs/contracts/upstream-pr.md)

| Gate | State |
|---|---|
| Differential proof against game.exe | not applicable: a d2d tooling claim; owner question 2 of the plan section 5 is open (the two-run and five-process tests stand in) |
| pr_guard clean | NOT run (the tool is in the upstream checkout); local `presubmit.py --quick`: 0 FAIL |
| One claim per PR | yes; the two engine changes are seams the claim's tests need, named above |
| Nothing else moved | `test_world_determinism` ok; the full `ctest` and `tools/presubmit.py` (full) NOT run (host load) |
| Independent verifier | NOT run |
| Limits in the body | yes (draft above) |

**PROOF: incomplete** (verifier not run; pr_guard not run; full ctest not run; the contract's game.exe differential does not apply and awaits the owner's answer). **Recommendation:** run the Opus verifier (singly) on branch `ladder3-statehash`, ask whether the thin event log should narrow the title, run pr_guard and the full presubmit, then post only after PR 1 (#1238) and PR 2 (#1239) are answered (one topic bundle, contract line 140) and with the owner's go.

### Choices for the verifier (added 2026-12-23, lead)

1. **`wait_for_level_builds` vs #1239 (V read, fork branch ladder2-frame-clock vs ladder3-statehash).** No overlap: the PR 2 branch does not define or use the switch (`git grep` empty), and #1239's own Limits say "level builds are not waited for under stepping; the World-tier test builds its levels before the first tick". This PR adds the switch (default off) and uses it only in its own tests, so the two do not conflict and do not double up; if #1239 later waits for level builds under stepping it can reuse this switch. The name matches the fork's lab switch for the old clock PR (#855), which is private and unposted. U: the maintainer may prefer another name; offer it in the body.
2. **Title.** Option A (as drafted): "game: d2d.statehash/1, a wider state hash with an event log in tick order". Option B (narrower, recommended by the thin log, 1 to 4 lines per run): "game: d2d.statehash/1, a wider state hash and event lines in tick order". The verifier picks; the body Limits already say the log is proven for the formatter and run equality, not for rich scenarios.

**Commands (not run):**

    git -C <wt-ladder3> push <the user GitHub fork remote> ladder3-statehash      # the user's GitHub fork: NOT done
    gh pr create -R psi29a/d2decomped --head shatteredeagle:ladder3-statehash --title "game: d2d.statehash/1, a wider state hash with an event log in tick order" --body-file <the draft above>

Re-run checklist (worker host, at nice 19): `cmake -S . -B build-l3 -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON`, `ninja -C build-l3 test_state_hash test_state_hash_procs test_world_determinism`, then each test from `build-l3/tests` with `D2_MPQ_DIR` set.
