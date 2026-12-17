# sr-p3-hash: scenario runner P3 (event log, state hash d2d.statehash/1, mutation tests)

> status: current, 2026-12-17 (card sr-p3-hash, TASK-74972). Plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md) section 2.5, the P3 row, risks R1 and R2. Previous phase: the sr-p2-loader record (docs/probes/sr-p2-loader.md once merged). Fork code is not in this repo (GPL); this file is the record.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commits (on the private remote)

| Sha | What |
|---|---|
| `dd14df49fdcb0cf7a28df42894c65b501896092e` | `components/scenario/statehash.{hpp,cpp}`, `sha256.cpp`, the event log in the runner, the CLI prints the new columns |
| `e809cf225f0fb19ad32d0964fdba803779f6ae4f` | mutation and control tests (`tests/game/test_sr_p3_statehash.cpp`), second tier of World timers and quest records in the hash |
| `dc9ebd2428e339c7b0faa904a37e346fb860693b` | the event log carries the fork's combat journal |
| `db7b4c8119a10b0cdbee47093c8b3da2b5cd5d95` | setup operations `merc` and `object`, `set_level` sets the experience, merc header in the hash, `docs/scenario-runner.md` (hash table, exclusions, gaps, event log) |

Branch `scenario-runner` on the private d2d fork remote (never a public one; `git remote -v` checked before each push). Proof (V): after the last push `git ls-remote <private remote> scenario-runner` printed `db7b4c8119a10b0cdbee47093c8b3da2b5cd5d95 refs/heads/scenario-runner`; each earlier sha was printed the same way after its push and is an ancestor (`git log --oneline` in the worktree lists the four above on top of P2's `daf65c1de`). Nothing written to the deployed binary directory, the data directory, the arm X run directories or the line branch; no process killed; every build and test at `nice -n 19`, ninja -j4.

## The hash (V by build and test; the full field table is in the fork's `docs/scenario-runner.md`)

- Stream: 64-bit little-endian words written field by field in a fixed order; nine sections (header, rng, players, monsters, missiles, ground, objects, kept, levels), each with a tag word and its own FNV, so a test can say which section changed.
- Columns: `fnv` (FNV-1a 64 over the bytes, the function the maintainer's test uses), `sha256` (same bytes; implemented in the runner library, checked against the FIPS vectors including the million-a), `rounded` (the maintainer's own hash of his own field set, floats to 1/1024: the upstream-compatible column).
- Rules kept (V by the tests below): no pointer, address, capacity or padding; floats and doubles by bit pattern; times relative to the start, 0 stays "never set"; per-level containers keyed by a pointer (`fight.kept`, `kept_missiles`, `loot.kept`, `other_npcs`, `doors`, `operated`, `wirt_gold`, `fissures`) written sorted by level id (a test fills the same map in two insertion orders and gets one hash).
- One finding while building: `GroundItem::expires` is a frame counter, not milliseconds; subtracting the start time from it made two runs with another clock origin differ at tick 0 (section `ground`). It is written as it is. Other frame counters (`QuestClock::frame`) likewise. Which other fields count frames rather than milliseconds is U beyond the ones the 300-tick control exercised.
- CLI line: `H <tick> <fnv> <sha256> <rounded> <monsters>`, then `events <count> <sha256 of the lines>` and `done <ticks>`; `--events FILE` writes the lines.

### Exclusions (R2) and known gaps (R1)

Excluded with a reason (listed in the fork doc): the View, camera and cues, the client's own rng (`UnitState::client_seed`, `Missile::client_seed`), the frame counter, sound state, the client's voice lines, the door hover flag, the save header's `last_played`, cached sums recomputed from stats and items (`Character::panel`, `psum`, combat sums, `Monster::stats`, `Missile::src`), pointers (a level goes in as its id).

NOT covered and not excluded on principle (the gap list for the "is the hash complete" review; I: no automatic guard for a field added to the World): the quest records of World (about 30 structs), stores, gambles and hire lists, NPC talkers, `seal_bosses`, the day, the hero's `hit_records`, `one_shots`, tome counts, charges, gear aura events and sources, hook filings, sequence state and `smove`, the pets' inner detail beyond the listed fields, monster path and re-path counters, `Missile::flight` and `rooms`, item caches. Many of these reach the hash one tick later through positions, life and rng; that is an argument, not a test (U). The card's Opus review is still open.

## Tests (all V, same host, nice 19)

`tests/game/test_sr_p3_statehash.cpp`, 12 s, needs the game data:

| What | Result |
|---|---|
| sha256 vectors (empty, abc, two-block, million a) | pass |
| Mutation cases, one World field changed per case through a live World after 60 ticks with monsters, items, a missile | 94 cases over all nine sections (header has 3 more by tick, time and `world.now`). Each case checks: the fnv and the sha256 change; the named section changes and no other section does; undoing the change gives the exact baseline hash. 0 failures |
| Order independence of per-level containers | same maps filled in two orders give one hash |
| Control: same inputs | 300 ticks, per-tick hash on fnv, sha256 and rounded identical between a run and a second run with the heap shifted and the clock origin moved from 2400 ms to 123457 ms (off the tick grid); the event lines identical |
| Control: other rng seed / other map seed / a command one tick later | each differs (a command one tick later: tick 10 differs, tick 1 equal) |
| Rounded column | equals a verbatim copy of the maintainer's `state_hash` at every tick of both runs; a 0.0001 cell drift of a missile changes `fnv` and not `rounded`; 0.01 changes both |
| The hash moves | more than 250 distinct values in 300 ticks |
| Regression set | `ctest -R "sr_p\|scenario_not\|test_world_determinism"`: 7 of 7 pass (the P2 runner test now also covers `merc`, `object` and the `set_level` experience) |

Each mutation case is a table row, so the case list is the coverage statement; a World field with no row is not tested (gap list above).

## Five parallel processes (V)

`scenario-run` five at once, each its own process (`tools/agentrun.sh`), two scenario files, checkpoints every 25 ticks:

| Scenario | Checkpoints | sha256 of the five `H`/`events`/`done` streams | sha256 of the five `--events` files | Distinct state hashes |
|---|---|---|---|---|
| 600 ticks, 8 zombies, a hand axe, level 9, four moves | 24 | all five `0af317871f929492580df3e1d4ee30fe521a3d8a41602fd4ad6f26d2b3438d1b` | all five `310eca9358ccc45c83ee38f68080cbd71b5a21dcf19316cc5e4a29368025996a` (12 lines) | 24 of 24 |
| 400 ticks, same plus `merc` (type 0, level 4) and `object` (class 108) | 16 | all five `116deb5b16f099e926f7750588df6c7c321d6d22d7eac02e9041685c714ad2f1` | all five `3aea112b99265dd1d9246efbd95a0db0f92edda05121985ec831cc1a94f48122` (21 lines) | 16 of 16 |

Limits (U): one host, one binary; cross-host identity is not claimed (plan 2.5). The hero in these files does not fight on purpose to scale; combat is in the in-process test (deaths, drops, 15 combat lines).

## The Fight-hook question (answered)

Do the upstream events suffice without a second hook in Fight? Two parts (V by reading the variant and by the logs above):

1. The World's own `Event` stream (15 kinds in `world.hpp`: level change, open UI, speech, quest news, music, trade result, ambient dip, service result, message, stone order, unique event, use cursor, reassigned, lightning, quest quake) is the CLIENT's queue. It has no combat: in a 300-tick fight run it held one line (the arrival `level_changed`). It does not suffice for "what happened in the fight".
2. No second hook is needed: the fork already has `CombatJournal` in `Fight` (cast, refuse, hit, miss, block, kill, hurt, missile hit; recording is a process-wide switch, nothing in the fight reads it). The runner switches it on and drains it each tick into `combat` lines (15 in the test run). Births, deaths and drops are derived from state changes (the upstream test's own method). Plain upstream, without the fork's journal, has only parts 1 and the derived lines, so on upstream a hit-by-hit log would need a hook in Fight (U, upstream not read this phase).

## Left

- The Opus review "is the hash complete" (card criterion 2, one review, singly): not run here (I was not asked to spawn it); the gap list above is its starting point.
- The gap list itself: each item is a candidate row for the mutation table; R1 has no automatic guard.
- The `--scenario` entry in the app and the reachability test of R6 (P4).
- Position fields in scenario files are whole cells (P2 limit, unchanged).
