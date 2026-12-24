# Verifier report: ladder PR 3, d2d.statehash/1 (fork branch ladder3-statehash)

> status: independent verifier pass (card verifypr3, TASK-75722, 2026-12-24), Opus, single. UNPOSTED; nothing pushed anywhere. Subject: fork branch `ladder3-statehash` tip `7e4666910` (one commit on upstream main `4c5eb09ce`) and its pack [pr-ladder3-statehash-evidence-pack.md](../research/pr-ladder3-statehash-evidence-pack.md). Plan row: [upstream-1-5-scenario-runner-plan.md](../research/upstream-1-5-scenario-runner-plan.md) section 3, PR 3.

Tags: V = verified in this pass (how named), S = taken from the pack or another doc, U = not verified, J = judgement.

## Verdict: INCOMPLETE

No counterexample to the claim: the hash, the tests and the two engine seams do what the code says, the tests pass here and cannot pass vacuously in the ways checked below. The pack is not ready for the standing go because its Limits are not true as written (the not-covered list misses members, finding H1), two numbers in the body overstate (M1, M2), and contract gates remain open (G1 to G3). None of this needs a code change to the claim; H1 needs either a few more hashed members or a longer Limits list.

### Missing items, exact

1. H1: extend the NOT COVERED list in `state_hash.hpp` and the PR body (or hash the Act 1 members) with the members named under H1, and say the list is not exhaustive for `Fight`, `Spawning` and `Monster` (only `World` and `World::Player` were swept).
2. M1: change "548 mutation cases: each hashed field changed changes the hash" to what the test does (548 cases over 10 sections, one per field or group, 64 of them container pushes that change a count; the header has 3 separate checks; not every written member has its own case).
3. M2: finding 1 names `test_world_determinism_procs` as on upstream main; it is not (it is #1238's). Reword, and tag findings 1 and 2 S (not re-run here).
4. Title: Option B (section 5).
5. G1: full `ctest` and full `tools/presubmit.py` on the worker host in the night window (neither run by the pack nor here).
6. G2: the owner's answer to plan section 5 question 2 (does the game.exe differential gate apply to a tooling PR). Until then the contract keeps the pack at `PROOF: incomplete`.
7. G3: post only after #1238 and #1239 are answered (one topic bundle, contract "PR spacing").

## Runs this pass (V)

All on the worker host from the existing build dir of the fork worktree (`build-l3`, GCC Release), `nice -n 19`, `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null`, `D2_MPQ_DIR` = the worker host's game data, each started through `tools/agentrun.sh verifypr3`.

| Run | Result |
|---|---|
| Binaries current? | worktree HEAD = `7e46669108f3`; no source under `components/game` or `tests/game` newer than `test_state_hash`; `state_hash.cpp` (23:03) older than `test_state_hash_procs` (23:06); `gamedata.cpp` and `ai.cpp` older than `test_world_determinism` (V, `find -newer`, `ls --time-style`) |
| `./test_state_hash` | exit 0, `state hash: 548 mutation cases over 11 sections, 0 failures`, `event log: 1 lines in 300 ticks` |
| `./test_state_hash_procs` (one round) | exit 0, `1000 ticks, 1000 distinct states, 4 event lines, 3 level changes, 5 processes`, `state hash across 5 processes: ok` |
| `./test_world_determinism` | exit 0, `world determinism: ok, 750 ticks alike` |
| `tools/pr_guard.py 4c5eb09ce HEAD` | `pr_guard: 0 FAIL, 0 WARN against 4c5eb09ce` (the pack said NOT run; the tool is in the fork worktree) |
| `tools/presubmit.py --quick --base 4c5eb09ce --build build-l3` | lint part: 0 FAIL; WARN siblings (unit kinds, net roles), data-gating (both tests), docs-sync; same as the pack. Its incremental GCC step started recompiling many test units and the host load passed 30 (A2 proving ground running), so I stopped it with `tools/agentreap.sh verifypr3`; the next `ninja` in `build-l3` finishes that rebuild. The three test binaries were not relinked (mtimes unchanged) |

Host load stayed under 30 except during the stopped presubmit build (peak 35, back to 27 within 30 s).

## Findings

### H1 (high): the not-covered list is incomplete; the Limits would say less is missing than is

V (script over `world.hpp` at `7e4666910`: each data member of `struct World` and `World::Player`, checked against `[.>]name` in `state_hash.cpp` and against the list in `state_hash.hpp`; nested structs filtered by hand). Members that are not written by `hash_state` and not on the list:

- Act 1 simulation state, inside the claimed scenario reach: `World::stones_pending`, `tristram_due` (the stones' portal), `stones_portal_in`, `cain_walk`, `cain_portal`, `cain_portal_closes`, `camp_cain_placed`, `stand_on` (an `ObjectEvent`).
- Other World state: `opening2` (Act 2 opening), `cues` (world sounds due later), `movie`, `save_due`, `split_levels`, `day_frames`, `first_turn`, `not_there`.
- `World::Player`: the Countess quest's held line (`world.hpp:359`, the `std::optional` member ending in `_line_held`), `sent_log`, `later_join`, `swung_at`, `voice_level` and the other `voice_*`, `own_screen`.
- Written as a size only, contents not walked, not on the list: `Hero::seq` (`out.count(hero.seq.size())`), `player_blows`, `pet_hits` (the code comment calls the last two within-frame queues; the list does not).
- Not state (host settings or pointers; J: fine to leave out, but say so once): `direct_casts`, `dismiss_effects`, `autoloot_gold`, `characters`, `host_warps`, `auto_party`.

Checked the other way (V): every name the list gives is indeed not written (`Missile::src`, `Monster::stats/npc/props`, `Pet::seq`, `merc_seq`, the Player and World names, `Fight::area_seen/pending`, `Spawning::marker_records`: 0 hits of `monster.stats` etc. in `state_hash.cpp`).

Not swept (U): `Fight`, `Spawning`, `Monster`, `Missile`, `UnitState`, `Item`. The pack says the list was "carried from the fork's list and found in upstream main by grep", which explains the gap: it was not re-derived.

Recommendation: hash the eight Act 1 members (they sit on the path the five-process test walks: Blood Moor, Cold Plains, Stony Field) with one mutation case each, put the rest on the list, and add "the list covers World and World::Player; the other structs were not swept" to the Limits. Without that, keep the list and the body sentence "the members not hashed yet are listed" is false.

### M1 (medium): "each hashed field changed changes the hash" overstates the 548 cases

V (script over `test_state_hash.cpp`): 548 `add(...)` calls, 548 distinct names, 0 duplicate bodies. Per section: players 164, monsters 144, game 133, objects 29, missiles 24, spawn 21, ground 12, levels 9, rng 8, kept 4, header 0 (the header has 3 separate checks, tick, start time, `world.now`, not counted). By kind: `bump` 324, `set` 115, `push` 60, `bump_f` 21, `push_keyed` 4, other 24. The 64 push cases change a container's count; they do not show that the pushed element's fields are walked.

About 268 of roughly 768 member names written in `state_hash.cpp` are never named in the test (V, heuristic name match; it over-counts a little), e.g. `Monster::fleeing`, `stunned_until`, `Player::running`, `Item::identified`. Since the walk writes each of them plainly, the hash does cover them (J); what the 548 cases prove is narrower than the body says.

The case loop itself is sound (V, lines 770-784): each case checks the hash changes, the named section changes, every other section stays, and undo restores the exact hash; a control hashes the same World twice equal. A mutation of a field that is not written would fail "the hash changes", so no passing case is vacuous.

Recommendation, body text: "548 mutation cases over 10 sections (one per field or group; 64 add an element to a container), plus 3 header checks: each case changes the hash, only in its own section, and undone it is back".

### M2 (medium): finding 1 compares against a test that is not on upstream main

V: `git ls-tree 4c5eb09ce tests/game/` lists `test_world_determinism.cpp` only; `test_world_determinism_procs` is #1238's (PR 1), not merged. The pack's sentence "The narrower hash of test_world_determinism_procs (PR 1) does not see it" is about #1238's branch. Findings 1 (five processes differ in `levels` at tick 295) and 2 (a second World on shared GameData differs in `kept` at tick 22) were not re-run here: reproducing them needs a build with the seam removed or the test changed, which this pass does not do (U for me, S from the pack). The mechanism is consistent with the code (V read): `GameData::poll_levels` (called from `world/tick.cpp:538` each tick) installs a build only when `wait_for(0)` says ready, so the tick of install depends on thread speed; with the flag set it calls `finish_job` (a blocking `future::get`) for every pending job in `std::map<int, ...>` (id) order.

Recommendation: write "found by this PR's tests on upstream main" and keep both findings tagged S until a lab run without the seam reproduces them (a lane-lab card if the maintainer asks).

### Low

- L1. Stale comment: `test_state_hash.cpp` lines 5-6 say the second run is "on the same GameData"; `play()` loads its own GameData per run (and finding 2 is why). Fix the comment.
- L2. "Five processes at once": the parent `popen`s all six children before reading, but reads them one after another; each child prints about 1000 lines of some 250 bytes, more than a pipe buffer, so children 1 to 5 block on write after a few hundred ticks until the parent reaches them (J from the code; not measured). They are separate processes with separate heaps (V read), so equality still means what it says; "at once" is only partly true. Say "five separate processes, started together".
- L3. The death sequence is written relative to the process-wide `deaths_started` at hash time (`state_hash.cpp:178`, `:571`). Two Worlds ticked interleaved in one process would make one World's hash depend on the other's deaths. Not exercised by the tests (they run Worlds one after another). Add one Limits line. Related upstream coupling (V read, `ai.cpp:378`): `ring_deaths` returns early when `deaths_rung == deaths_started`, a per-Spawning number compared with a global; a fresh World normalises on its first ring, which is why the two in-process runs agree.
- L4. `wait_for_level_builds` is an `inline std::atomic<bool>` at namespace scope (process-wide), set by the tests and never reset; every GameData in the process follows it. Default false keeps `poll_levels` byte-for-byte the old path (`||` short-circuits; V read; `test_world_determinism` ok, V run). The maintainer may prefer a GameData member; offer it in the body (the pack already offers the name).
- L5. Both scenarios set every live hostile monster to one hit (`set_life_fine(256)`) before each tick, so kills and drops happen. Deterministic and the same in every run (J: not a test cheat in the contract's sense, it does not make an assertion pass), but the body should say it ("monsters are put at one hit each tick").
- L6. Asserts in the tests are live in Release (V: `tests/CMakeLists.txt` lines 5-9 strip `-DNDEBUG`; the compile line of `test_state_hash_procs.cpp.o` has no `-DNDEBUG`), so the procs test's non-vacuity asserts (1000 lines, 3 hops, more than 500 distinct hashes, event lines above 0) do run.

## Checks that found nothing (recorded attempts)

1. Vacuous mutation case: none possible with 0 failures (see M1); no duplicate case bodies (V script).
2. Hash of a constant: refuted, more than 250 distinct hashes in 300 ticks (in-process) and 1000 of 1000 (procs); another seed differs from tick 1 (in-process) and over the stream (procs control) (V, test code and run).
3. Empty event log making equality trivial: the procs test asserts `event_lines > 0` (4 lines, V run); the in-process run has 1 line, so its event equality is near-trivial (that is the title question, section 5).
4. Same process or shared heap in the five-process test: each child is a separate `popen` of the binary with `--stream`, own GameData (V read).
5. Shared global state between the two in-process runs: `deaths_started` is handled relatively (L3); `wait_for_level_builds` is on for both; each run loads its own GameData (V read). Other engine statics: not swept (U).
6. Order dependence of keyed containers: maps keyed by pointer are written sorted by level id (`by_level_id`, `keyed`, doors, repicked); `stocks`, `kept_gambles`, `npc_talkers` are `std::map` with integer keys (V, `world.hpp:619-626`); `Pet::buff_stats` (`unordered_map`) is sorted before writing; the arrays walked without a count are fixed-size `std::array` (V, `units.hpp`, `fight.hpp`, `d2s_items.hpp`); a test case shows fill order does not matter for `kept`.
7. Time handling: `t()` writes times relative to the start with 0 and `~0u` sentinels; `frame()` subtracts `start/40`, exact because ticks advance in whole 40 ms steps from the start, so the off-grid origin 123457 still agrees (V read, and the two-run check passes).
8. Engine lines with defaults (12 lines): `ai.{hpp,cpp}` add a read-only accessor; `gamedata.{hpp,cpp}` add the flag and one `||` in `poll_levels`; `CMakeLists.txt` adds the source. No behaviour change with the flag off (V read).

## Section 5: title

Option B: `game: d2d.statehash/1, a wider state hash and event lines in tick order` (J, V numbers). The event log holds only the 15 `ev::Event` kinds, kills and drops are not Events (V: `static_assert(variant_size == 15)` and the formatter), and the runs give 1 line in 300 ticks and 4 in 1000, so "an event log" in the sense of modding plan 1.5 (a scenario's monsters, missiles and drops) is not what the PR delivers. Option A promises the 1.5 "same event log" and the maintainer would read it that way. The body Limits already say the log is thin; the title should agree.

## Contract gates (docs/contracts/upstream-pr.md)

| Gate | State after this pass |
|---|---|
| Differential proof against game.exe | not applicable to a tooling claim, owner question open (G2): blocks `PROOF: complete` |
| Address-anchored, no U link | no game.exe address in the claim; the two findings are S, not in the claim (OK once M2 is reworded) |
| pr_guard clean | V: 0 FAIL, 0 WARN |
| One claim | yes (J): the two engine seams are needed by the claim's tests and named; no second gap folded in |
| Nothing else moved | `test_world_determinism` ok (V); presubmit `--quick` lint 0 FAIL (V); full ctest and full presubmit not run (G1) |
| Independent verifier | this report |
| Limits in the body | present but not true until H1 and M1 are fixed |
| No test cheats | none found (L5 disclosed); asserts live in Release (L6) |

## Files read

`AGENTS.md`, `lanes/decomp/CLAUDE.md`, `docs/contracts/upstream-pr.md`, `docs/research/upstream-1-5-scenario-runner-plan.md` (PR 3 row and U list), the pack at `0291f5fc64`, and at fork `7e4666910`: the full diff (`state_hash.{hpp,cpp}`, `tests/game/test_state_hash.cpp`, `tests/game/test_state_hash_procs.cpp`, `ai.{hpp,cpp}` around `deaths_started`, `gamedata.{hpp,cpp}` `poll_levels` and `finish_job`, `world/tick.cpp:530-542`), `world.hpp` (member sweep), the container declarations in `units.hpp`, `fight.hpp`, `d2s_items.hpp`, `level.hpp:389`, `tests/CMakeLists.txt:5-9`, `tools/pr_guard.py` and `tools/presubmit.py` usage text.
