# PR candidate evidence pack: ladder PR 3, d2d.statehash/1 (a wider state hash and event lines in tick order)

> status: local candidate, UNPOSTED. Verifier (Opus, verifier-pr3-statehash-2026-12-24.md, on branch agent/verifypr3) said INCOMPLETE; its findings H1, M1, M2, L1 to L5 and the title are fixed in this revision (card pr3fix, 2026-12-24); G1 (full ctest and presubmit, night step), G2 (game.exe differential) and G3 (posting order) are open. Pack first written by card pr3pack, TASK-75721, 2026-12-23. Plan: [upstream-1-5-scenario-runner-plan.md](upstream-1-5-scenario-runner-plan.md) section 3, row PR 3. Fork record of the original work: [../probes/sr-p3b-hashfix.md](../probes/sr-p3b-hashfix.md). Nothing is pushed to GitHub; the branch is on the private remote only. Independent of #1239 (PR 2): the branch is on upstream main, not on `ladder2-frame-clock`.

Tags: V = verified this session (command named), S = secondary, U = not verified.

- **Claim (one):** `game: d2d.statehash/1, a wider state hash and event lines in tick order`: a library (`components/game/state_hash.{hpp,cpp}`) that hashes the World's simulation state in 11 sections, and `take_event_lines`, a text line per `ev::Event` the players were told, in tick order. Library and tests; no game.exe claim (plan section 5, question 2: the contract's differential does not apply, the proof is the tests below).
- **Branch:** `ladder3-statehash` in the private d2d fork checkout (worktree `wt-ladder3`), one commit `6ab378c91` on upstream main `4c5eb09ce` (amended from `7e4666910` after the verifier), author `shatteredeagle <26069301+shatteredeagle@users.noreply.github.com>`, no trailers. V: `git push <private remote> ladder3-statehash` then `git ls-remote` of it printed `6ab378c91fdece9b9509b1fc2aa5bf82c9124ac1` (force-with-lease over the old tip). The GitHub remotes were not pushed to.
- **Size:** 9 files, +2061 / -1 (`git diff --stat 4c5eb09ce`): library 843 lines (`state_hash.cpp` 775, `.hpp` 68), tests 1206 lines, engine 12 lines (below).
- **Ported from the fork (S, sr-p3b-hashfix):** the field walk of `components/scenario/statehash.cpp`. Dropped for upstream: the sha256 column, the "rounded" column (his own function is already in his test), the debug split switches, the 16 `static_assert(sizeof)` guards (they would break his builds on every added member; named as a Limit instead), and the runner (PR 4).

## Engine changes (two, small, both found necessary by the tests)

| Change | Why | Risk |
|---|---|---|
| `game::wait_for_level_builds` (`gamedata.hpp`, `GameData::poll_levels`), default false | A level build that finishes "when its thread is done" is installed at a tick that depends on the wall clock; the wider hash sees it (finding 1). With the flag, pending builds are installed in id order at the next poll | Same name and meaning as the fork's lockstep switch in #855; a merge of #855 or PR 2 touching it needs a rebase (U, not checked against #1239's head). Default behaviour unchanged (V: `test_world_determinism` still `ok`) |
| `deaths_started_count()` (`ai.hpp`, `ai.cpp`) | `Monster::death_seq` and `Spawning::deaths_rung` are numbers from `deaths_started`, a process-wide counter never reset between games (S, the fork found it; V in code: `ai.cpp:365,422`). The hash writes them relative to it | read-only accessor |

`ev::Event` is NOT changed (the plan's U: not needed; `take_event_lines` visits the existing variant, a `static_assert` on `variant_size == 15` and a test case per alternative keep it in step).

## Findings the wider hash made (S: not re-run on upstream main), all about code that is in upstream main

Both were found with this PR's tests while the seam was being built; neither was re-run in this revision on upstream main alone (that needs a build with the seam removed or the tests changed; not cheap, and a lab run if the maintainer asks). They are not part of the claim.

1. **Five processes differ without the build seam.** Measured against `test_world_determinism_procs` from #1238 (PR 1, not merged: upstream main has only `test_world_determinism`), not against upstream main. `test_state_hash_procs` (before `wait_for_level_builds`): process 1 differed from process 0 at output line 296; per-section digests of two single runs differed in `levels` only (the set of installed levels, tick 295). Cause S: neighbour levels are built on threads and installed by `poll_levels` when done (the verifier read `poll_levels` and `finish_job` and found the mechanism consistent with the code, V read). The narrower hash of #1238's `test_world_determinism_procs` does not see it.
2. **A second World on the same GameData differs.** Before each run loaded its own GameData: two runs in one process differed at tick 22 in section `kept` (the neighbour town's NPC patrol timers, `other_npcs`): the first run installed neighbours as it went, the second found them installed. Cause S (same as 1, install time); not traced further (U). The in-process test now loads fresh data per run.
3. The fork's own finding, re-stated: the death counters above (S).

## Proof (V, build `build-l3`, GCC Release, upstream main + this commit, `nice -n 19`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null`, `D2_MPQ_DIR` = the worker host's game data)

| Check | Command | Result |
|---|---|---|
| Mutation cases | `./test_state_hash` | 600 cases, 0 failures; per section: game 165, players 184, monsters 144, objects 29, missiles 24, spawn 21, ground 12, levels 9, rng 8, kept 4 (10 sections with cases; the header has 3 separate checks: tick, time since the start, `world.now`). One case per field or group, not one per written member; cases that push into a container (about 64) show the container's count is walked, not the element's fields. Each case changes one field of a live World (300 ticks of a Barbarian fighting in Blood Moor, plus a missile, a pet, a merc): the hash changes, only its own section changes, undone it is back. The verifier checked the loop is not vacuous (V) |
| Order independence | same | the kept sets hash alike whatever order the levels were filled in |
| Two runs | same | 300 ticks, per-tick hash and event lines equal between run 1 (clock origin 2400 ms) and run 2 (origin 123457 ms, off the tick grid, heap shifted by 64 allocations), each on its own GameData; both runs put every live hostile monster to one hit before each tick (`set_life_fine(256)`), so kills and drops happen; more than 250 distinct hashes in 300 ticks; another character seed differs from tick 1 |
| Event lines | same | every one of the 15 `ev::Event` alternatives has its own line with its fields, in the order said, lists emptied; two events of one kind differ by field |
| Five processes | `./test_state_hash_procs`, 3 rounds (this revision: 1 round, ok) | each round: 5 separate processes started together (not fully concurrent: the parent reads their pipes one after another, a child blocks when its pipe fills) + 1 control (another seed), 1000 ticks, 3 level changes by `arrive`, 1000 distinct states, equal streams (hash, event digest, 11 section digests per tick); control differs; `ok` 3 of 3 |
| Nothing else moved | `./test_world_determinism` | `world determinism: ok, 750 ticks alike` |
| Rebuilt after the verifier's fixes (V, this revision) | `nice -n 19 ninja -C build-l3 test_state_hash test_state_hash_procs test_world_determinism`, then each from `build-l3/tests` with `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null D2_MPQ_DIR=$HOME/d2d-lab/data` through `tools/agentrun.sh` | `test_state_hash` exit 0, 600 cases, 0 failures; `test_state_hash_procs` exit 0, `1000 ticks, 1000 distinct states, 4 event lines, 3 level changes, 5 processes`, `ok`; `test_world_determinism` exit 0, `ok, 750 ticks alike` |
| pr_guard | `python3 tools/pr_guard.py 4c5eb09ce HEAD` in the fork worktree | `0 FAIL, 0 WARN` (V, on `6ab378c91`) |
| Local lint | `tools/presubmit.py --quick --build build-l3` | 0 FAIL; WARN: siblings (unit kinds, net roles: the hash covers player, merc, pet and monster, not a second player's input path; the client/host split is not hashed separately), data-gating (the tests read game data without `patched`), docs-sync (no `.md`) |

## Residual risks and Limits (go into the PR body as limits, not choices)

- **What was swept (V: a script over `world.hpp` and `fight.hpp` at the fork tip, each data member of `World`, `World::Player` and `Fight::Hero` matched against `[.>]name` in `state_hash.cpp` and against the list in `state_hash.hpp`; the verifier's script for World and Player gave the same result).** `Fight` (apart from the members named), `Spawning`, `Monster`, `Missile`, `UnitState` and `Item` were NOT swept member by member (U); the list says so.
- **Hashed in this revision (they were missing; each has a mutation case):** `World` stones_pending, tristram_due, stones_portal_in, cain_walk, cain_portal, cain_portal_closes, camp_cain_placed, stand_on, opening2.told, movie, save_due, end_movie, split_levels, first_turn, day_frames, not_there; `World::Player` own_screen, sent_log_joined, later_join, voice_level, voice_level_at, voice_checked, voice_until, swung_at, voice_found, talking, hostile_at, the Countess line held-time member, greeted, returning, portal_pair, had_gidbinn, raising, right_before, kept_left, kept_right.
- **Not covered, with the reason (state_hash.hpp has the same list):**
  - the 22 quest records of World after Act 1's six (radament to eve, tainted to tombs): bodies not walked yet (Act 2 to 5; the scenario reach is Act 1);
  - `World::cues` (sounds due later): tried and taken out. Written in, the two-run control failed at tick 141 (V, a dump of both runs: a class line, sound 2219, is due in the run whose clock origin is off the tick grid and not in the other). Cause not found (U); it may be a real origin dependence of the class-line repeat rule (J);
  - `World::Player` sent_log (a copy of the quest bits told to the client), relations, body, store; `Hero::tomes`; `Hero::hit_records` blows (keys only); `Hero::seq` (a span into game data: its length only, derived from the hashed mode and class, J); `Hero::player_blows` and `pet_hits` (within-frame queues: their sizes only; empty between ticks, J); `Pet::seq` and `merc_seq` (pointers); `Missile::src`; `Monster::stats`, `::npc`, `::props`; `World::day`, doors_laid, wanted_near, objects_inited, greeted_with, group_last, announced; `Fight::area_seen`, `pending`; `Spawning::marker_records`;
  - 35 `Fight::Hero` members no name in the file writes (listed in `state_hash.hpp`: reassigned, storm_struck, merc_npc, conviction, ... life_sent). Not examined one by one; most look like caches or values derived from hashed state (J). If one is real state the hash misses it;
  - host settings and pointers, not state (J): `direct_casts`, `dismiss_effects`, `autoloot_gold`, `characters`, `host_warps`, `auto_party`, `game_data`, the references of `Loot` and `Fight`.
  Nothing fails the build when a member is added to the World and not hashed (no size guards upstream): the mutation cases name what is hashed today.
- **The mutation test proves less than "every field".** 600 cases (list above) cover one field or group each; about a third of the member names the walk writes have no case of their own (the verifier's heuristic count was 268 of about 768, before this revision; not recounted). Since the walk writes each plainly, the hash does cover them (J); what the cases prove is the cases' own fields and that the walk is a pure function of the state.
- **The event log is thin.** Only what `World::players[].events` holds, 15 kinds. Kills and drops are not Events upstream, so the 300-tick run has 1 line and the 1000-tick run 4 (level changes). The log in tick order is proven for the formatter and for equality between runs, not for rich scenarios. The title says "event lines" for that reason (Option B, the verifier's pick).
- **The tests put every live hostile monster to one hit before each tick** (`set_life_fine(256)`), so kills and drops happen in a short run. Deterministic and the same in every run; it is a scenario input, not a way to make an assertion pass (J, the verifier agrees).
- **Five processes started together, not fully concurrent:** the parent reads the children's pipes one after another and each child prints about 1000 lines of some 250 bytes, more than a pipe buffer, so children 1 to 5 block on write until the parent reaches them (J from the code, not measured). They are separate processes with separate heaps (V read), so equality means what it says.
- **Process-global state the hash and tests touch:** `deaths_started` (the death counter) is process-wide; the hash writes the death sequence relative to it, so two Worlds ticked interleaved in one process would make one World's hash depend on the other's deaths (not exercised: the tests run Worlds one after another). `ring_deaths` in `ai.cpp` compares a per-Spawning number with that global and returns early when they are equal; a fresh World normalises on its first ring, which is why the two in-process runs agree (V read). `wait_for_level_builds` is an `inline std::atomic<bool>` at namespace scope: process-wide, set by the tests and never reset, so every GameData in the process follows it. Default false keeps `poll_levels` on the old path (`||` short-circuits; V read, `test_world_determinism` ok). A `GameData` member would be the alternative if the maintainer prefers it; offered in the body.
- Asserts are live in Release in these tests (V: `tests/CMakeLists.txt` strips `-DNDEBUG`), so the procs test's non-vacuity asserts (1000 lines, 3 hops, more than 500 distinct hashes, event lines above 0) run.
- One host, one compiler (GCC Release, Linux); not built with clang, MSVC or on macOS here (CI would, U); cross-host identity is not claimed (floats by bit pattern, so a different libm could differ, U).
- Scenario reach: Blood Moor and two more levels, Act 1; a Barbarian; no shrine, chest, merc fight or death-heavy run; 1000 ticks.
- Equality holds with `wait_for_level_builds` set and fresh data per run (findings 1, 2); with it unset, two runs of a World on a normal build differ in the installed-level state by the clock.
- `levels` writes every installed level's NPC seeds and `nearby` order: it moves when a level is installed, so it is a function of the build seam.

## PR body draft (title and body for the later post; not posted)

Title: `game: d2d.statehash/1, a wider state hash and event lines in tick order`

> Modding plan 1.5 asks that two runs of a scenario give the same event log and state hash. `tests/game/test_world_determinism.cpp` hashes players, monsters, missiles, ground items and the rng. This adds `components/game/state_hash.{hpp,cpp}`: the same idea over more of the World (11 sections: header, rng, players, monsters, missiles, ground, objects, kept, spawn, game, levels), so a mismatch names the section, and `take_event_lines`, a line per `ev::Event` in tick order. Floats by bit pattern, times relative to the run's start, containers keyed by a pointer sorted by level id.
>
> Tests: `test_state_hash` (600 mutation cases over 10 sections, one per field or group: each case changes the hash, in its own section only, and undone it is back; about 64 of them push into a container, which shows the count is walked and not the element's fields; three more checks cover the header; two runs equal at every tick, each on fresh game data, with the heap shifted and the clock origin moved; every event kind formatted) and `test_state_hash_procs` (five separate processes started together, not fully concurrent because of pipe buffers; 1000 ticks, three level changes, equal; another seed differs). Both scenarios put every live hostile monster to one hit before each tick, so kills and drops happen.
>
> Two small engine changes the tests needed: `wait_for_level_builds` (off by default and process-wide, like the death counter; pending level builds are installed in id order instead of when their thread is done, which the wider hash showed to differ between processes; a `GameData` member is the alternative if you prefer it) and `deaths_started_count()` (the hash writes the death sequence relative to a process-wide counter).
>
> Limits: `World`, `World::Player` and `Fight::Hero` were swept member by member against the hash; each member is hashed or on the not-covered list in `state_hash.hpp` with a reason (22 quest records after Act 1's six, `World::cues`, a few Player and Hero members, pointers); `Fight`, `Spawning`, `Monster`, `Missile`, `UnitState` and `Item` were not swept. Nothing fails the build when a member is added and not hashed. The event log holds the 15 `ev::Event` kinds only (kills and drops are not events), so it is short in a fight. Two Worlds ticked interleaved in one process would share the death counter. One host and compiler; a Barbarian in Act 1.
>
> Agent: Claude Code

## Gates (docs/contracts/upstream-pr.md)

| Gate | State |
|---|---|
| Differential proof against game.exe | two readings, both recorded; treat as NOT covered for now (coordinator, 2026-12-24). Reading 1: the owner's 2026-12-23 10:49 decision (a ladder with the two-run test and N=5 parallel as the stand-in for the differential, named for PR 1 and PR 2) also covers PR 3. Reading 2: it does NOT cover PR 3 until the owner says so (plan section 5, question 2 stays open for a tooling PR). Until the owner picks reading 1 the contract keeps this at `PROOF: incomplete` |
| Address-anchored, no U link | no game.exe address in the claim; findings 1 and 2 are S and outside the claim |
| pr_guard clean | V: `python3 tools/pr_guard.py 4c5eb09ce HEAD` in the fork worktree on `6ab378c91`: 0 FAIL, 0 WARN |
| One claim per PR | yes; the two engine changes are seams the claim's tests need, named above |
| Nothing else moved | `test_world_determinism` ok (V, this revision); `presubmit.py --quick` lint 0 FAIL (V, verifier); the full `ctest` and the full `tools/presubmit.py` are NOT run: a separate night step on the worker host (verifier G1) |
| Independent verifier | run: INCOMPLETE; this revision answers it; a second pass (or the verifier's re-read) for GO is still to come |
| Limits in the body | yes (draft above), now with the sweep and the not-covered reasons |
| No test cheats | none found (verifier); the one-hit scenario input is disclosed |

**PROOF: incomplete** (full ctest and presubmit not run; the game.exe differential question open, see the gate row; no verifier GO yet). **Posting stays gated** on: #1238 and #1239 answered (one topic bundle, contract "PR spacing"), the verifier's GO, and the owner's go. Nothing is posted.

### Choices for the verifier (settled 2026-12-24)

1. **`wait_for_level_builds` vs #1239 (V read, fork branch ladder2-frame-clock vs ladder3-statehash).** No overlap: the PR 2 branch does not define or use the switch (`git grep` empty), and #1239's own Limits say "level builds are not waited for under stepping; the World-tier test builds its levels before the first tick". This PR adds the switch (default off) and uses it only in its own tests. The name matches the fork's lab switch for the old clock PR (#855), which is private and unposted. U: the maintainer may prefer another name or a `GameData` member; offered in the body.
2. **Title: Option B**, the verifier's pick (the log is 1 to 4 lines per run, so "event lines", not "an event log"): `game: d2d.statehash/1, a wider state hash and event lines in tick order`. Used in the commit, the body and the command below.

**Commands (not run):**

    git -C <wt-ladder3> push <the user GitHub fork remote> ladder3-statehash      # the user's GitHub fork: NOT done
    gh pr create -R psi29a/d2decomped --head shatteredeagle:ladder3-statehash --title "game: d2d.statehash/1, a wider state hash and event lines in tick order" --body-file <the draft above>

Re-run checklist (worker host, at nice 19): `cmake -S . -B build-l3 -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON`, `ninja -C build-l3 test_state_hash test_state_hash_procs test_world_determinism`, then each test from `build-l3/tests` with `D2_MPQ_DIR` set.
