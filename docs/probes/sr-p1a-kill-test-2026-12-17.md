# P1a kill test: world-tier determinism across 5 processes and two levels (2026-12-17)

> status: current. Card srp1a. Scenario runner plan P1a (`agent/srdesign:docs/research/scenario-runner-build-plan.md`). Scratch clones only; the fork checkout was not edited, committed to or pushed. No patch text is in this repo (GPL). Tags: V = command output seen in this run, U = not verified.

## Verdict: GO for P1b (world tier). Kill criterion K1 not triggered.

Five same-seed processes ran 1000 ticks each, across four level changes, and gave byte-identical per-tick hash streams, on both refs, in 4 rounds on upstream (V). Two different-seed processes gave different streams (V, negative control). What this does NOT cover is in "Limits".

## What was run (all V)

| Item | Value |
|---|---|
| Scratch clones | `sr-scratch/p1a` (upstream main `d4533c915`, detached) and `sr-scratch/p1b-line` (fork line `didle/line-20261209`, `e882f88bd`), both local clones of the fork's source checkout with the remote removed |
| Build | `cmake -S ../p1a -B . -G Ninja -DCMAKE_BUILD_TYPE=Release` (6.5 s), then `nice -n 19 ninja -j4 test_sr_p1a_probe`: UP 4 min 38 s wall (14 min 28 s user; the first attempt stopped on two compile errors in my probe, 8.8 s and 12 s to fix, counted separately); LINE 3 min 40 s wall (12 min 44 s user). Host load average 18 to 25 during all runs |
| Probe | one new file `tests/game/test_sr_p1a_probe.cpp` (176 lines) derived from `tests/game/test_world_determinism.cpp`: same `state_hash` and same command chooser; single run (no second in-process run); prints `tick hash16 monsters players` per tick; 1000 ticks; argv[1] is the map/game-data seed (also the character's rng seed); `arrive()` into Cold Plains at tick 250, Stony Field at 500, Blood Moor at 750. Start level Blood Moor. The log lines `level: Cold Plains ... through a hop` etc. appeared in each run |
| Game data | `D2_MPQ_DIR` set to the fork tests' data dir (read only). Tests did not skip (1000 hash lines per run). No `d2video` or `d2xvideo` mpq there: warnings only |
| 5 same seed | `tools/agentrun.sh d2-srp1a --ttl 600 -- run5.sh`: five processes at once, `nice -n 19 test_sr_p1a_probe 4660 > rawN.txt`, plus two others (seeds 4661, 4662) at the same time, hash lines extracted with `grep -E '^[0-9]+ [0-9a-f]{16} '` |
| Rounds | 1 round plus 3 repeats on UP (4 rounds), 1 round on LINE |

## Hash stream digests (sha256 of the 1000-line output, V)

| Run | UP `d4533c915` | LINE `e882f88bd` |
|---|---|---|
| proc 1 to 5, seed 4660 | all five `63ac775d51c2d22b31da4a7ac5be452d5aaf222fa14f9b10886bad54ad96453c` | all five `783743fb529cbc34d39bd4ec18d0565ada3d9bc86d56517a187bae23de526afc` |
| seed 4661 (control) | `34894568ef55c1de6f8832cff3a2d750d300279702b95ed5bb0ce8679100624c` | `6bbaa8a2e3bdbf91e55bc7b951b70e8a6f5659480c0bd38a4eaa6db06a12d96d` |
| seed 4662 (control) | `36fd9193a45b86ab7ae56f09becce49d5f6cb16ab032a7108aea2d5516d8bf7f` | `a692e681de76cb72afcebbd8bc081f6e0a10f5a909e28f2944c5b2ad7f548d6f` |

- All five seed-4660 files `cmp` equal on both refs; first divergent tick: none (V). Seeds differ from the first line (V).
- UP and LINE differ from each other from tick 0 (V `cmp`). Cause not investigated (the line carries fidelity commits upstream lacks; U).
- Negative-control note: my first control used the argument only for the character's rng, which does not reach the hash; seeds 8 and 9 then gave the same stream as seed 7 (V). The argument was then wired to the game-data seed and the control came out different. A seed that does not reach the hash is a trap for the real runner: the proof must show a changed seed changes the stream.

## Three suspects of the plan, what this run says

1. Async level builds (`std::async` plus poll in the tick): the probe changes level four times and the engine builds neighbours on its threads during ticks, under a load average of 18 to 25, and no stream differed (V). Not shown: that a build was ever late for a tick that wanted it (U; it did not change a hash, but I did not instrument it). UP has no wait switch; the plan's fix stays advised, not proven necessary at this tier.
2. Frame clock: not exercised. The probe calls `World::tick` with a virtual clock (`now_ms` stepped by `kTickMs`), no `main.cpp` loop (U for the session tier).
3. Address-ordered containers keyed by `const Level*`: five processes have different addresses (ASLR on this host: U, not checked) and the streams agree across three level changes (V), so no iteration order on those containers reached the hash within 1000 ticks. This only covers state the hash covers (monsters, missiles, ground items, players, rng; hash from the upstream test).

## Limits (what the GO does not mean)

- World tier only: no session, no `main.cpp` loop, no devctl, no client timers (plan sources 2, 4, 5, 6 not exercised).
- Level changes are `arrive()` calls at fixed ticks, not walks through warps; one character, one player, one class (Barbarian), no town, no quests, no vendors, no saves.
- The hash is the upstream test's: it omits items' contents, quest state, NPC state, automap, merc and pets beyond what is listed. Identity of this hash is not identity of the world.
- 1000 ticks (40 s of game time) per run; the plan's proof needs 3000+ with checkpoints. Same host, same binary; cross-host identity is a non-goal (U).
- The probe also ran with `-O3` Release; a Debug or sanitizer build was not run.

## Next

P1b may start (clock source and build wait). The streams here are the reference for a P1b regression check: rerun `run5.sh` after P1b on the same two refs' successors and expect equal streams per ref. Open box for the card: none; the probe lives only in the scratch clones (`sr-scratch`, outside this repo) and is not pushed.
