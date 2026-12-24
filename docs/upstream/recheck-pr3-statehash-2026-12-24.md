# Final re-check: ladder PR 3, d2d.statehash/1 (fork branch ladder3-statehash at 96f10693d)

> status: final re-check (card recheckpr3, TASK-75728, 2026-12-24), Opus, single. UNPOSTED; nothing pushed, the fork untouched. Subject: fork branch `ladder3-statehash` tip `96f10693d` (one commit on upstream main `4c5eb09ce`) and the pack `docs/research/pr-ladder3-statehash-evidence-pack.md` at `5dbcdf380a` (branch agent/pr3fix3, now on main). Previous pass: [reverifier-pr3-statehash-2026-12-24.md](reverifier-pr3-statehash-2026-12-24.md) (`9e5e8194c2`, INCOMPLETE).

Tags: V = verified in this pass (how named), S = taken from an earlier doc or log I did not re-derive, U = not verified, J = judgement.

## Verdict: INCOMPLETE

The behaviour-neutral finding of the re-verifier still holds: since `ea0a243dc` no code line changed (V, `git diff ea0a243dc 96f10693d`: one file, `components/game/state_hash.hpp`, every changed line a `//` comment; `git diff --stat 4c5eb09ce 96f10693d` lists the same nine files). pr_guard is clean (V, re-run). The full ctest is good enough (section 3). What blocks GO is a small set of comment and text items, all fixable without a code change:

1. **H1 is still open (high).** The new header says of nine structs "Each is hashed or listed below", and the body says the same. That is not true yet: 12 members of those nine are neither hashed nor listed, five of them simulation state (section 1.1). Another 20 or so members of nested structs the walk reaches are also missing (section 1.2).
2. **The pack's gates are stale (medium).** The gate row and the PROOF line still say "the full `ctest` and the full `tools/presubmit.py` are NOT run" and that the presubmit "was stopped at worker load 46". Both have run since. The pack should record the results in section 3, and say that the base-ctest comparison was not made (section 3).
3. **The siblings sentence's tag points at code that does not exist (low).** It says "(J, not checked against #1238's host code)". #1238 adds one file, `tests/game/test_world_determinism_procs.cpp` (V, read-only `gh api repos/psi29a/d2decomped/pulls/1238/files`), so it has no host code. Section 2 gives a sentence that is checked.

## 1. H1: sweep of every struct the hash reaches

Method (V). I wrote my own parser, not the fixer's script. It runs over `world.hpp`, `fight.hpp`, `ai/units.hpp`, `d2s/d2s_items.hpp`, `gamedata/spawning.hpp`, `items/loot.hpp`, `gamedata/level.hpp` and `d2s/d2s.hpp` at `96f10693d`. It strips comments and strings and follows struct nesting. It joins declarations that run over several lines, splits `a = 0, b = 1` into one member per name, skips brace initialisers, and drops statics, functions, `using` and enums. Result: 1486 members in 119 structs. Each member counts as hashed only when `state_hash.cpp` (comments stripped) writes it **through the variable of its own struct** (`monster.x`, `hero.x`, `player.x`, `pet.x`, `missile.x`, `unit.x`, `item.x`, `spawning.x`, `state->x`, `world.x`, `world.fight.x`, and the nested prefixes such as `hero.smove`). It counts as listed only when the name appears inside the `NOT COVERED` block, which runs to "Hashed since". The name-only match the earlier passes used hides gaps: `UnitState::path_type` is hashed, so `Monster::path_type` looked hashed too. Two more weak points of that match: a word in the prose ("told", "sound", "look") read as a listed member, and the fixer's script missed every `std::function<...(...)>` member, apparently because the parens inside the template argument made it look like a function.

### 1.1 The nine structs the header names: unhashed and unlisted members

| Struct | Member | Declaration (V read) | Kind (J) | Proposed list heading |
|---|---|---|---|---|
| Monster | `path_type`, `path_steps` | `units.hpp:274`, `:278`: its path's type and steps (+0x3c, +0x91), set at a walk's start and by re-paths | simulation state. `next_path_type`/`next_path_steps` are hashed, and so are `UnitState`'s fields of the same names | simulation state, not hashed yet (or hash them: two `out.u`) |
| Fight::Hero | `landing_mark` | `fight.hpp:191`: Leap's landing `UnitState` | simulation state. `Monster::landing_mark` is hashed (`state_hash.cpp:200`), the hero's is not | simulation state, not hashed yet |
| Missile | `row` | `units.hpp:725`: a shrine's thrown potion's damage row | simulation state | simulation state, not hashed yet |
| Missile | `look`, `sound` | `units.hpp:709` (a `MissileInfo*` it is drawn as), `:781` (its sound id) | pointer / sound | sound and client look state |
| Fight | `skill_base`, `skill_level`, `hero_level`, `players_hostile` | `std::function` hooks | host settings | within-call flags, pointers and host settings of Fight |
| Fight | `told` | `fight.hpp:532`: skills logged as not built yet | diagnostic log | same |
| Spawning | `each_unit` | `std::function` | host setting | host settings and pointers |

All other members of World, World::Player, Fight::Hero, Fight, Spawning, Monster, Missile, UnitState and Item are hashed through their own variable or named in the block (V, same script). Two notes. The 17 World quest records the script flags (`lam_esen` ... `summoner`) are covered by the range "radament to eve, tainted to tombs" (J: a range, not names). `Fight::level`, `rng`, `loot` and `cues` are references and fall under "the references of Loot and Fight" (J: the phrase is loose, and naming them would cost nothing).

### 1.2 Nested structs the walk reaches (outside the nine): unhashed and unlisted

The header does not claim these, but the brief asks for every struct the hash reaches. Reached means the walk writes at least one member through that struct's variable.

| Struct (where walked) | Member | Kind (J) |
|---|---|---|
| Fight::Hero::Pet (`put_pet_more`) | `gear` (`fight.hpp:250`, its MonEquip items, worn) | simulation state (items affect its speed and damage) |
| | `made_props`, `made_attack_rate` (`:248`, its speeds as made, before buffs) | simulation state, may be derived (J) |
| Fight::Hero::SkillMove (`state_hash.cpp:315`) | `from_x`, `from_y`, `took_off` (`fight.hpp:350`) | simulation state of a skill move |
| Fight::Hero::Striker, `player.struck_by` / `player.killer` (`:401`, kind and id only) | `x`, `y`, `player_owned` (`fight.hpp:335`, fixed when the life is lost) | state |
| Loot (`world.loot`: `ground`, `next_id`, `ground_level`, `kept`, `found_uniques` hashed) | `blessed_find`, `blessed_until` (`loot.hpp:88`, the wisps' find blessing and its end) | simulation state (it changes drops) |
| | `level`, `rng`, `character`, `player`, `standing`, `gold_sharers`, `class_voice`, `corpse_items` | references, pointers, `std::function` |
| Spawning::LevelState (`state->...`) | `objects` (`spawning.hpp:82`, a `shared_ptr<ObjectRooms>`: object placement as it stands) | state behind a pointer |
| Spawning::Repick (`:617`) | `old_file`, `file` (`Dt1File*`) | pointers |
| World::Door (`:513`, mode and when) | `hovered` (`world.hpp:570`, a hover's last change) | client look |
| World::Player::Corpse (`:432`) | `gfx` | client look, derived (J) |
| Loot::GroundItem (`put_ground`) | `label`, `rgb` | display |
| d2s Header (`player.character.header`) | `version`, `name`, `cls`, `level`, `last_played`, `hotkeys`, `appearance`, `tints`, `difficulty`, `map_id` | save-file fields; `level` and `difficulty` may be duplicated by hashed stats and monster fields (U) |
| Level (levels section: `id`, `npcs`, `nearby`, `npc_base`, `trap_kind`) | 59 other members (layout, tiles, rooms, warps, walk grid) | built game data, a function of the build seam (J); not swept for in-play mutation (U) |

`World::Player::body` (listed as a whole) and `Hero::player_blows` (sizes only, listed) cover their nested structs. View, Foe and the other structs the script found are not reached by the walk (J from the prefixes; Foe is a per-call view).

### 1.3 Recommendation

The cheapest truthful fix is a comment and body edit only. Add the members in 1.1 to the `NOT COVERED` block under the headings given. Add a line for the reached nested structs of 1.2 ("nested, not hashed: Pet gear, made_props, made_attack_rate; SkillMove from_x, from_y, took_off; struck_by/killer x, y, player_owned; Loot blessed_find, blessed_until and its references and hooks; LevelState objects; Repick old_file, file; Door hovered; Corpse gfx; GroundItem label, rgb; the save header's own fields; Level beyond its NPC seeds and nearby order"). In the body Limits, add "a monster's path type and steps, the hero's landing mark, a thrown potion's damage row, a pet's gear and the wisps' blessing" to the simulation-state list. A comment-only amend needs only a pr_guard re-run (J: the tests compile the same code). Hashing `Monster::path_type/path_steps` and `Hero::landing_mark` would be a code change: it needs a mutation case each, the three tests and a new neutral check of the amend (it is still outside the engine lines, so neutrality holds, J).

## 2. The three body sentences

All three are in the pack's body draft (V, read).

- **World::cues: true as far as I can read.** It matches the header's reason and the re-verifier's V read of the two-run dump (S). Cause U, said as U.
- **Data-gating: true.** The tests skip without data (`SKIP` paths, re-verifier V) and run the same data twice. `test_world_determinism` reads game data the same way (S).
- **Siblings: the claim holds, the tag is wrong.** Co-op partners are entries of `World::players`, and the walk hashes every one (`state_hash.cpp:479-480`, V). The other players' state on other levels is reached through `World::elsewhere`, a pointer list into the same players (`world.hpp:1190`, V). The host's session and LAN state live outside the World, in `apps/d2d/session*` and `components/net/lan.hpp` (V, `git grep` at `4c5eb09ce`). The Fight flags `remote_monsters`/`players_elsewhere` are on the list. Proposed replacement for the tag: "(J; partners are entries of `World::players`, which the walk covers; the host's session and LAN state live in `apps/d2d/session` and `components/net`, outside the World)".

## 3. Evidence

| Item | State |
|---|---|
| Full ctest on `96f10693d` | V (read the worker host's night log, step4-2, worktree `wt-ladder3` at `96f10693d`, clean, binaries 02:30 after the commit 02:15): `99% tests passed, 2 tests failed out of 1043`; 29 `(Skipped)`; `test_state_hash`, `test_state_hash_procs`, `test_world_determinism` Passed. Failures: `test_mpq` (`filesystem error: cannot copy file: Permission denied` on the read-only data folder's `d2sfx.mpq`) and `test_outdoor` (`Assertion assets.data.ids.monstats == 734 && ... superuniques == 66 && corpsefire failed`, a data-set check) |
| "Both fail identically on base `4c5eb09ce`" | **Not shown.** The earlier run (step2, 00:57) is a branch build, not the base: its ninja log compiles `state_hash.cpp.o` first and its ctest runs `test_state_hash` (V). Both failure messages are the same there. Both are environment and data failures that the diff cannot reach (J from the messages). `test_mpq` is classified as upstream's test bug on this data (S, `docs/probes/dx-fkfollow2.md`), and `test_mpq`/`test_outdoor` failed on a pristine upstream in the fork port (S, an older upstream). The pack should say exactly that, not "identical on base" |
| Full presubmit on `ea0a243dc` | V (read step3d log): `1 FAIL, 5 WARN`. strict-build fails on `apps/d2d/ui.cpp` and `tests/test_d2s.cpp:442`, both `-Werror=array-bounds` under GCC 16, neither in the diff. Re-verifier: upstream CI green on base (S). The 5 WARNs (siblings x2, data-gating x2, docs-sync) are answered by the body (section 2) |
| pr_guard on `96f10693d` | V, re-run in `wt-ladder3`: `pr_guard: 0 FAIL, 0 WARN against 4c5eb09ce` |
| Behaviour-neutral at defaults | holds (re-verifier V at `ea0a243dc`; no code line changed since, V) |

## 4. What turns this into GO

1. Amend the comment (1.3) and the body Limits. Fix the siblings tag (section 2). Re-run pr_guard.
2. Update the pack: gate row, PROOF line, the ctest and presubmit results (section 3), and the base wording.
3. Then GO on the claim, still gated on #1238 and #1239 being answered (both open, V `gh api`) and on the coordinator's go.

## Recorded attempts that found nothing

- A code change hidden in the comment-only amend: none (V diff).
- A stale tip in the fork worktree: none (`git rev-parse HEAD` = `96f10693d`, `git status` clean, V).
- Name collisions hiding a gap among the hashed members of the nine structs beyond those in 1.1: none found by the per-variable check (V script; a member written through an alias variable I did not list would show up as a false gap, not a false pass).

## Files read

`AGENTS.md`, `docs/agents/rules-short.md`; the re-verifier report (`9e5e8194c2`); the pack at `5dbcdf380a`. At fork `96f10693d`: `state_hash.hpp` (whole), `state_hash.cpp` (greps and the lines cited), the eight headers above (whole, through the sweep script), `git diff ea0a243dc 96f10693d`. Night logs step1, step2, step3d, step4-1, step4-2 (heads, tails, greps). Upstream PRs #1238 and #1239, read-only `gh api`.
