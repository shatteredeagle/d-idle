# Re-verifier report: ladder PR 3, d2d.statehash/1 (fork branch ladder3-statehash)

> status: independent re-verifier pass (card reverifypr3, TASK-75725, 2026-12-24), Opus, single. UNPOSTED; nothing pushed anywhere, the fork is untouched. Subject: fork branch `ladder3-statehash` tip `ea0a243dc` (one commit on upstream main `4c5eb09ce`) and the pack `docs/research/pr-ladder3-statehash-evidence-pack.md` at branch `agent/pr3fix2` tip `198181698b`. First pass: [verifier-pr3-statehash-2026-12-24.md](verifier-pr3-statehash-2026-12-24.md) (branch `agent/verifypr3`, `b5336d029a`).

Tags: V = verified in this pass (how named), S = taken from the pack or the first verifier, U = not verified, J = judgement.

## Verdict: INCOMPLETE

The owner's condition for the ladder exception holds: **the engine lines are behaviour-neutral at defaults** (section A, V). No counterexample to the claim; the tests pass on the current binaries; pr_guard is clean on `ea0a243dc`. Not GO yet, because the brief's sweep standard (every member of the six structs hashed or listed with a reason) fails: the six structs have unhashed members that are not on the list, several of them simulation state (section B, H1-residue). The Limits stay true as written ("not swept"), so this is not a false claim. It is an open item the brief names, and it costs only a comment and body edit.

### Missing items, exact

1. **H1-residue (high).** Add the members under B.1 to the NOT COVERED comment in `components/game/state_hash.hpp`, each with a reason, or hash the simulation-state ones with a mutation case each. Then change the body Limits from "`Fight`, `Spawning`, `Monster`, `Missile`, `UnitState` and `Item` were not swept" to "swept the same way; each member is hashed or listed". Either way the commit is amended: re-run pr_guard and the three tests (a comment-only edit needs no new mutation cases, J).
2. **Body sentences (medium):** (a) the `siblings` WARN: presubmit asks "Say so in the PR if not"; the body does not. One sentence: the hash covers player, merc, pet and monster in one walk; it has no client/host or second-input split. (b) `World::cues`: the body lists it with no reason. Say why it is out (written in, it made the two-run control fail with the clock origin moved; cause not found). That is a possible origin dependence, and the maintainer should see it in the body, not only in a header comment. (c) data-gating: optional; upstream's `test_world_determinism.cpp` has the same pattern (reads data, skips without it, no `patched` gate; V, `git show 4c5eb09ce:...` has 0 `patched`).
3. **G1 (open, unchanged):** the full `ctest` has not run. The full presubmit stops at strict-build on the worker host's GCC 16.2.1 (section C), before ctest. Run `ctest` on `build-l3` in the night window, or presubmit through its docker path (`validate-linux`), and record the strict-build failure as host-compiler noise outside the diff.
4. **G3 (unchanged):** post only after #1238 and #1239 are answered.

Closed by this pass: pr_guard on `ea0a243dc` (the pack said "pending"), the behaviour-neutral reconfirmation, M1, M2, L1, title.

## Runs this pass (V)

On the worker host, fork worktree `wt-ladder3` at `ea0a243dc` (clean, `git status` empty), build `build-l3`, each run through `tools/agentrun.sh reverifypr3` at `nice -n 19`, with `SDL_AUDIODRIVER=dummy ALSOFT_DRIVERS=null D2_MPQ_DIR=<the worker host's game data>`. Load 19 to 24 throughout (under 30). No build, no pkill.

| Run | Result |
|---|---|
| Binaries current? | `test_state_hash` 01:07:55, `test_state_hash_procs` and `test_world_determinism` 01:07:20; newest sources `state_hash.cpp` / `test_state_hash.cpp` 01:06:33; `find components tests -newer test_state_hash_procs` empty. The commit time 01:08:21 is the amend; `git diff 6ab378c91 ea0a243dc` touches only those two files, both older than the binaries (V `ls --time-style=full-iso`, `find -newer`) |
| `./test_state_hash` | exit 0: `600 mutation cases (10 sections with cases: game=165 ground=12 kept=4 levels=9 missiles=24 monsters=144 objects=29 players=184 rng=8 spawn=21; the header has 3 checks), 11 sections in all, 0 failures` |
| `./test_state_hash_procs` | exit 0: `1000 ticks, 1000 distinct states, 4 event lines, 3 level changes, 5 processes`, `state hash across 5 processes: ok` |
| `./test_world_determinism` | exit 0: `world determinism: ok, 750 ticks alike` |
| `python3 tools/pr_guard.py 4c5eb09ce HEAD` | `pr_guard: 0 FAIL, 0 WARN against 4c5eb09ce` |

## A. Behaviour-neutral recheck (the owner's condition): NEUTRAL

V (read `git diff 4c5eb09ce ea0a243dc` of every file outside the four new ones; `git diff --stat` lists exactly five: `components/game/CMakeLists.txt`, `ai.cpp`, `ai.hpp`, `gamedata/gamedata.cpp`, `gamedata/gamedata.hpp`).

- `gamedata.cpp:2638` `GameData::poll_levels`: the condition becomes `wait_for_level_builds.load() || job->second.wait_for(std::chrono::seconds(0)) == std::future_status::ready`. With the flag false, `||` evaluates the old expression and nothing else. Same branch, same `install_level(... finish_job(...))`, same `erase`, same iteration order over `builder->jobs`. The only added work is one seq_cst atomic load of a value nobody writes in the engine. It adds no lock or wait and does not change which thread installs or when: the futures and `want_level` are untouched. Byte-for-byte the old path in behaviour.
- `gamedata.hpp:55`: `inline std::atomic<bool> wait_for_level_builds{false};` plus `#include <atomic>`. Constant-initialised (no dynamic init, no static-order issue). The only writers are `tests/game/test_state_hash.cpp:160` and `tests/game/test_state_hash_procs.cpp:102` (V `git grep` over the tree: the other hits are the definition and the one read). ctest runs each test binary as its own process, so the never-reset flag cannot leak into another test (J from CMake's per-file executables, `tests/CMakeLists.txt:50` GLOB_RECURSE).
- `ai.cpp:423` / `ai.hpp:359`: `deaths_started_count()` returns `deaths_started`, nothing else. `start_dying` (`:422`, `++deaths_started`) and `ring_deaths` (`:378`, `:394`) are unchanged lines. The death counter's increments, order and comparison are untouched. The only callers are `state_hash.cpp:178` and `:581` (V grep).
- `components/game/CMakeLists.txt`: adds `state_hash.cpp` to the `game` static library. That file has only `constexpr` namespace-scope data (no constructor runs at load, V read). `hash_state` takes `const World&` and `const GameData&`, with no `const_cast` or `mutable` in the file (V grep). `take_event_lines` (it empties the players' event lists) and `hash_state` are called only from the two new tests; no engine or app code calls them (V grep).
- Threading and ordering of level installs at defaults: unchanged (above). The run agrees: `test_world_determinism` ok on this build (V run).

Verdict: neutral. The ladder exception's condition (1) holds at `ea0a243dc`. A later amend that touches only `state_hash.{hpp,cpp}` or the tests keeps it. A change to any of the five lines above means re-checking.

## B. First verifier's findings

### B.1 H1, the not-covered list: partly fixed; six structs now swept, residue open

World and World::Player (V, my own sweep script over `world.hpp` at `ea0a243dc`: each data member at struct depth matched against `[.>]name` in `state_hash.cpp` and against `state_hash.hpp`). Each member is hashed or listed, except `World::actor` (a pointer), `turn_done` (a `std::function`) and `elsewhere` (a `Player*` vector filled during a turn). All three are not state (J), but they belong on the "host settings and pointers" line. Fight::Hero: the 35-name list is right, but it misses three names declared on the same lines as listed ones: `armor_override` (with `armor_pct`, `fight.hpp:202`), `cast_unit_type` (with `cast_unit`, `:220`) and `hook_filing` (with `merc_hook_filing`, `:318`). Low.

The six structs not swept by the fixer, swept now (V, same script: `units.hpp` UnitState `:73`, Monster `:141`, Missile `:691`; `d2s_items.hpp` Item `:83`; `fight.hpp` Fight `:82`, depth 1 only; `spawning.hpp` Spawning `:53`. Heuristic parser: names in nested structs and multi-line declarations may be missed). Members not written by `hash_state` and not on the list:

| Struct | Unhashed, unlisted | Note (from the declaration comment; state or not is J) |
|---|---|---|
| UnitState | `jump`, `jump_step` | a leap's arc while in the air: simulation state |
| | `shape` | the unit's collision shape (set at creation; may be derived, J) |
| | `client_seed`, `client_seeded` | the client unit's look seed |
| Monster | `given_to_hit`, `given_fire` | a revived pet's to-hit and fire from a state: combat state |
| | `first_sight`, `taunt_sound`, `flee_sound`, `help_sound`, `sounded`, `skill_sound`, `seq_sound`, `seq_sounds`, `sound_ms`, `neutral_ms`, `step_ms`, `sound_tick` | sound bookkeeping; `first_sight` is AI flag 0x10 (a sent event) |
| | `one_shots`, `looks` | overlay and think-state bits |
| Missile | `motion` | the motion record stepped each frame (Blizzard shard, Meteor): simulation state |
| | `guide`, `hunted`, `hit_count`, `heal`, `way_seed` | guided-missile target, burst count, hit-43 damage, do-35 seed: simulation state |
| | `light`, `clt_burn`, `clt_frame`, `clt_hit_range`, `clt_launched`, `clt_light_to`, `client_seed`, `client_seeded`, `birth_sound`, `prog_sound_phase` | client-side and sound state |
| Item | `fresh`, `set_stamp`, `set_list_freed`, `charm_short`, `lists_worn` | runtime, "not saved"; `fresh` changes a low weapon's base damage |
| | `flags`, `tome`, `set_lists`, `rw_extra`, `charm_prefix`, `main_props`, `set_list_sizes`, `ear_class`, `ear_level`, `realm` | save-format fields (`flags`: "the named flags win over it", so mostly redundant, J) |
| Fight | `kept_pending` | the kept counterpart of `pending` (listed) and of `kept_missiles` (hashed): state |
| | `cloaks`, `kills`, `missile_frame`, `missile_sounds`, `neutral_ms`, `neutral_gap`, `sound_rng` | state between ticks (`kills`: a queue "since the World last looked") |
| | `casting_merc`, `casting_unit`, `flight_part`, `merc_blow`, `dry_absorb`, `item_summoned`, `frame_crowd`, `actor`, `heroes`, `open_door`, `players_elsewhere`, `remote_monsters` | within-call flags, pointers or a host setting (J) |
| Spawning | `regions` | per-level monster regions; `rules::region_sets` adds rows to them during play (`monsters.hpp:53` comment): state |

Recommendation: the cheapest truthful fix is to list them in `state_hash.hpp` under four headings (simulation state not hashed yet; sound and client state; within-call flags and pointers; save-format fields) and to change the body sentence (missing item 1). Hashing `jump`, `Missile::motion/guide/hunted/hit_count/way_seed`, `Fight::kept_pending` and `Spawning::regions` would be better for a "wider hash", but each then needs a case and a re-run (J). Until one of the two is done, H1 is open under the brief's standard. The body's present Limits are still true.

### B.2 M1: fixed

The pack and body say "600 mutation cases over 10 sections, one per field or group ... about 64 push into a container", plus 3 header checks. This matches the run (V, above) and the test's header comment (V, `test_state_hash.cpp:1-11`). Small detail: `grep` counts 66 `push(` and 5 `push_keyed(` calls in the test (the helpers' definitions are in that count), so "about 70" is nearer than "about 64" (low, V grep).

### B.3 M2, finding tags: fixed

Finding 1 now says it was measured against #1238's `test_world_determinism_procs`, not upstream main. Findings 1 to 3 are tagged S, and the pack says they were not re-run on upstream main (V, read the pack). L1 (stale comment) is fixed: `test_state_hash.cpp:9` says "each on its own GameData" (V).

### B.4 Title: Option B adopted

The commit subject (V `git log -1`), the pack title, the body and the `gh pr create` line all read `game: d2d.statehash/1, a wider state hash and event lines in tick order`.

### B.5 `World::cues` removal: reason acceptable as a Limit, body must carry it

The header gives the reason (the two-run control failed at tick 141 with it hashed: a class line, sound 2219, was due only in the run whose clock origin is off the tick grid; cause not found, U). Taking a field out because it broke the control is acceptable only if the PR says so where the maintainer reads it. It may be a real origin dependence of the class-line repeat rule (J, the pack says the same). Today the body names `World::cues` without the reason (missing item 2b). Also worth a decomp-lane note as a candidate finding (a lab or emulator card if pursued). Not part of this claim.

## C. Presubmit triage

- **FAIL strict-build (V, `build-presubmit/presubmit-build.log` written 02:02 for `v0.18.0-gea0a243dc`, flags `-Wshadow -Wconversion -Wno-sign-conversion -Werror`, host GCC 16.2.1).** Two errors, both `-Werror=array-bounds`: `apps/d2d/ui.cpp:76` (`std::shift_right` on `std::array<unsigned short,4> entries` in `open_npc_menu`) and `tests/test_d2s.cpp:442` (`memset` at `expected.data() + 0x34`). Neither file is in the diff (V `git diff --name-only`). `test_d2s.cpp`'s compile line has no `components/game` include path (V, the logged command: `tests`, `d2s`, `txt`, `mpq`, `log`, `compcode` only), so this PR cannot reach it. `ui.cpp`'s failing function is identical to base. Its include chain in the error goes through `palette.hpp`, not a changed header, and the added `<atomic>` and one declaration cannot change that function's diagnostics (J). Upstream CI is green on the base commit `4c5eb09ce` (V, read-only `gh api .../commits/4c5eb09ce/check-runs`: `CI ok success` and the platform jobs). Verdict: host-compiler noise, pre-existing, not this PR's. The PR body need not mention it. The pack should say why the full presubmit is red, and that ctest did not run (G1).
- **WARN siblings x2 (unit kinds, net roles):** presubmit's text asks the PR to say so. The pack's table explains both, the body does not (missing item 2a).
- **WARN data-gating x2 (both new tests):** tests that read game data with no `patched` gate. They are data-version-independent determinism tests and skip without data (V: `SKIP` paths at `test_state_hash.cpp:157`, `test_state_hash_procs.cpp:100`), the same as upstream's own `test_world_determinism.cpp`. Optional body clause.
- **WARN docs-sync:** no `.md` changed. Acceptable for a library and tests (J). The maintainer's `todo.md` row is the usual place if he wants one; offer it, do not add it unasked.

## D. Recorded attempts that found nothing

1. Default-path change in `poll_levels` through evaluation order or a side effect of the load: none (A).
2. A write to `deaths_started` or a change in `ring_deaths`: none (A, unchanged lines).
3. An engine caller of `hash_state` / `take_event_lines` that would empty event lists in a normal game: none (V grep).
4. Dynamic initialisation added to the `game` library: none (A).
5. Stale binaries giving a false pass: no (V mtimes, clean tree).
6. Test leak of the process-wide flag across ctest entries: no, one process per test (J, A).

## Contract gates after this pass

| Gate | State |
|---|---|
| game.exe differential | covered by the owner's ladder exception; condition (1) reconfirmed here (A, V) |
| No U link in the claim | OK (findings S, outside the claim) |
| pr_guard clean | V on `ea0a243dc`: 0 FAIL, 0 WARN |
| One claim | yes (J) |
| Nothing else moved | `test_world_determinism` ok (V); strict-build red on host GCC outside the diff (C); full ctest NOT run (G1) |
| Independent verifier | first pass INCOMPLETE; this pass INCOMPLETE on items 1 to 3 |
| Limits in the body | true as written; incomplete under the sweep standard (item 1) and two sentences missing (item 2) |
| No test cheats | none found; the one-hit scenario input disclosed |

## Files read

`AGENTS.md`, `lanes/decomp/CLAUDE.md`, `docs/contracts/upstream-pr.md`, the first verifier report (`b5336d029a`), the pack at `198181698b`. At fork `ea0a243dc`: the diff of `components/game/CMakeLists.txt`, `ai.{cpp,hpp}`, `gamedata/gamedata.{cpp,hpp}`; `state_hash.hpp` (whole); `state_hash.cpp` lines 1-290, 447-452, 549-626, 735-767; `world.hpp`, `fight.hpp`, `ai/units.hpp`, `d2s/d2s_items.hpp`, `gamedata/spawning.hpp` (member sweep and the declarations quoted); `rules/monsters/monsters.hpp:45-80`; `tests/game/test_state_hash.cpp:1-12` plus greps; `tests/CMakeLists.txt:43-50`; `tools/presubmit.py:286, 500-560, 640-700`; `build-presubmit/presubmit-build.log`.
