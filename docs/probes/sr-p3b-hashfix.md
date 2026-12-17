# sr-p3b-hashfix: the state hash after the Opus review

> status: current, 2026-12-17 (card sr-p3b-hashfix, TASK-74991). Fixes the gaps of [sr-p3-hash-review.md](sr-p3-hash-review.md) in the scenario runner's `d2d.statehash/1` ([sr-p3-hash.md](sr-p3-hash.md) is the first record; plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md) section 2.5, risk R1). Fork code is not in this repo (GPL); this file is the record.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commits (private remote, branch `scenario-runner`, each pushed the day it was made)

Start: the P4 tip `b86553701`. Proof (V): `git ls-remote` of the private remote printed `e4455c55142cf18333bd30aeb6366bcfcc77452e refs/heads/scenario-runner` after the last push; each sha below was printed the same way after its push. Only the private remote was used (`git remote -v` checked); nothing under the deployed binary directory, the data directory, the arm X run directories, the det* worktrees or the line branches was touched; every build and run at nice 19, ninja -j4.

| Fix (review no.) | Sha | What | Mutation cases (V: the table in `test_sr_p3_statehash`, 0 failures) |
|---|---|---|---|
| 1 | `9df13bf38` | `GroundItem::timed`, `asleep` (their writes sat after a `//`, so never hashed) and `room` | ground.timed, ground.asleep, ground.room |
| 2 | `ff67b6289` | the four Spawning generators and every level's room and early seeds in section `rng` (sorted by level id); `Fight::rng` (a reference to `World::rng`) no longer hashed twice | 6 |
| 3 | `65e3ec2cb` | per installed level, in section `levels`: every NPC and object's seed, unit id, shrine, trap, locked, the arrow-trap kind, the neighbour order | 8 |
| 4, 5 | `5f9ed5f65` | new section `spawn`: per level spawn records, slots, rooms up, live rooms, sweeps, order, group rooms, seeds laid, gold, dying rings, repicked tiles, id counters, deaths rung, populated list, room order, super uniques, rescue cages, game quest words, client rings; `Loot::found_uniques` in `ground` | 23 |
| 6 | `54ec70707` | `static_assert(sizeof)` on 16 hashed structs (World, World::Player, Fight, Hero, Pet, Monster, Missile, UnitState, Loot, GroundItem, Spawning, LevelState, Npc, Level, d2s::Item, d2s::Header), x86-64 Linux libstdc++ | compile-time (V: a probe build printed the 16 sizes; the guards then compile) |
| 7a | `1e39be761` | the Monster field gap: AI state words, move and path state, leap, whirl, breath, sequence, quest-unit fields, resist arrays, `death_seq` | 120 |
| 7b | `6bb50f0ab` | `Missile::flight`, `rooms`, `area_radius`, the shared owner seed; `UnitState::brain` | 29 |
| 7c | `e187859cd` | Hero potions, buffs, charges, casting and sequence state, merc think state, pending summons, within-frame queue sizes, Pet detail | 122 |
| 7d | `ffb58f8f5` | new section `game`: Act 1 quest records (den, andy, burial, tower, tools, cain), quest clock count, World timers and flags, stocks, kept gambles, NPC talkers, hire lists, Fight game-wide members; header hand skills, weapon set, waypoints, intros, congrats | 143 |
| tools | `e4455c551` | debug switches `D2D_SR_SECTIONS=1` (section digests on the `H` line) and `D2D_SR_SPLIT=1` (sub-sections); `docs/scenario-runner.md` in the fork lists all of the above | none (they do not change the hash) |

Total (V, `tests/test_sr_p3_statehash`): 548 mutation cases over 11 sections (was 94 over 9), 0 failures; each case changes one field, checks that its section hash changes and no other, and that undoing it restores the hash. Regression set (V, `ctest -R "sr_p|scenario_not|test_world_determinism"`): 7 of 7 pass.

## What the controls found (V)

Run after each slice (the in-process test: 300 ticks, a second run with the heap shifted and the clock origin moved from 2400 ms to 123457 ms, hash compared per tick, per section on a mismatch). Three false differences appeared as fields were added, each a field I had written in the wrong form; none is nondeterminism of the game across processes:

1. `Spawning::deaths_rung` is compared with `Monster::death_seq`, both numbers from `deaths_started` in `ai.cpp`, a process-wide counter that is never reset between games. Two worlds in one process get different absolute numbers. Real hidden global state (the processes of the five-process check start at 0, which is why the old hash never showed it). The hash writes "deaths started and not yet rung" and the death number relative to the counter (a small accessor `deaths_started_count()` was added to `ai`).
2. `Hero::last_frame` is the client frame number (ms / 40), so it counts from the clock origin: written relative to the start's frame.
3. `Hero::action_ms` is a duration, not a time: written plain. `t()` now also leaves the "never" value `~0u` (`storm_next`, `hurricane_next`) alone.

## The controls and digests after the fixes (V)

| Control | Result |
|---|---|
| heap shift and clock-origin shift, 300 ticks, fnv, sha256 and rounded per tick | alike |
| other rng seed, other map seed, a command one tick later | each differs (tick 10 differs, tick 1 equal for the moved command) |
| the rounded column equals a verbatim copy of the maintainer's function at every tick | yes |
| world tier, five parallel `scenario-run`, `multi` (600 ticks, 24 checkpoints) | all five stream digests `fc2915ae96cada1d8039a7e232f387aee2a146f780d7c53e0c80b3d4eeaa9ecc` (24 distinct states), event digests `310eca9358ccc45c83ee38f68080cbd71b5a21dcf19316cc5e4a29368025996a` (unchanged: events do not depend on the hash) |
| world tier, five parallel, `multi2` (400 ticks, 16 checkpoints, merc and object) | stream `acf53d1f1222d924ba933bb19aff9f74bbbce47e3dcf1d25491571ea6122e1d2` (16 distinct), events `3aea112b99265dd1d9246efbd95a0db0f92edda05121985ec831cc1a94f48122` |
| session tier, five parallel `d2d --scenario`, `session3` (seed 3, 260 ticks, 13 checkpoints) | stream `108b7f01fe5b16f059abb96db8c822cc2a60e957ed6fc6fa364c3cfe98b5cccf` (13 distinct), events `c645f8b6f1e7c5496cf150fac217e1afb96022be9c3143bf4e60e4003784d3d7` |
| session tier, five parallel, `session4` (same file, map seed 4) | stream `748431500044455e7ee497c9fcb1ebd36c745f23ae88442c89b790b05028c486`, events `d6d4ac21d306aa09ed8a665f2f958d20a3af0bef46f0e5c6543ac182d66a8406` |

The old stream digests (`0af31787...`, `116deb5b...`, P4's `2866bed8...`) changed because the stream is longer, as expected; the event digests are the same as before. No process of the five ever differed, so the hidden state the review listed did not hide a real nondeterminism in these scenarios (same host, same binary; cross-host identity is not claimed, plan 2.5). Limits (U): the scenarios touch Act 1 only, the hero fights little, no shrine, chest or merc-heavy run beyond `multi2`.

## Why the session tier hash is not the world tier hash (P4 finding 4): isolated (V)

Scenario: seed 3, class 4, start level 2, 20 ticks, no commands, both tiers with `D2D_SR_SECTIONS=1 D2D_SR_SPLIT=1`. Equal in both tiers at ticks 10 and 20: the header, the generators (`rng`), monsters, missiles, `kept`, `levels`, and the `rounded` (upstream-compatible) column: so the generators, the hero's position, the monsters and the ground items under the maintainer's own field set agree. Different:

1. **The hero's inventory records.** Same items (`hax`, `buc`, four `hp1`, `tsc`, `isc`, same places) but the app's hero carries a random item `seed_low` and `uid` per item (deterministic across runs, so the five-process check passes), the world tier's hero has 0 in both. Cause: the app makes its character by the new-character path, which rolls item seeds; the world tier builds it directly. It also moves `Loot::next_id`'s section (`ground`).
2. **The quest clock** (`quest_clock.frame` in `objects`, `count` in `game`): the session tier's counts differ from the world tier's (P4 note: the client's world clock primes on the first frame).
3. **The spawning bring-up** (`spawn`: rooms up and live, the room and client-ring state) differs from tick 10: a consequence of the clock offset and the arrival (S: not traced further).

So the guesses of P4 were half right (hero creation, time origin) and the hero's generator is not one of them (`rng` is equal). Making the tiers equal needs the world tier to roll the item seeds like the app (or the setup `give` to take seeds from the scenario): a card for the P5 proof only if "session = world" is wanted; "session against session" and "world against world" stand as the proof (U for any claim across tiers).

## Left (honest list)

- The 22 other quest records of World (radament .. eve, tainted .. tombs) and these members are still in no section: `Missile::src`, `Monster::stats`, `Monster::npc`, `Monster::props`, the `HitRecords` blows (only their keys are hashed), `hook_filing`, `Pet::seq` and `merc_seq` (pointers), `World::Player` `talking`, `hostile_at`, `relations`, `body`, `raising`, `right_before`, `kept_left`, `kept_right`, `portal_pair`, `had_gidbinn`, `greeted`, `returning`, `store`, `tomes`; `World::day`, `doors_laid`, `wanted_near`, `objects_inited`, `greeted_with`, `group_last`, `announced`, `Fight::area_seen`, `pending`, `Spawning::marker_records`. Named in the fork's `docs/scenario-runner.md` as "not covered" instead of silent. The size guard catches a new member in any hashed struct but not these old ones. A scenario that leaves Act 1 needs the quest records first.
- The config switches (`autoloot_gold`, `direct_casts`, ...) are still not written once in the header (review fix 7, L).
- The hash is a function of state; "identical hash = identical state" holds for what is listed, per the table above. U: whether each M field of the review is empty or recomputed between ticks.
- A scenario with a shrine, a chest, a merc fight and a death-heavy run, and a longer run (thousands of ticks), would exercise the new fields more than the 600-tick files do.
