# sr-p5-proof: the determinism proof of the scenario runner (plan section 4, rows T1 to T7)

> status: in progress, 2026-12-18 (card sr-p5-proof, TASK-74974). T1 to T5 done and green, T6 and T7 below. Plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md) "The proof (P5)". Fork code is not in this repo (GPL); this file is the record. Earlier phases: sr-p3b-hashfix, sr-p4-driver, sr-next.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commits cited (private remote only)

Branch `scenario-runner` on the private d2d fork remote (`git remote -v` read first; no public remote used). Proof (V): `git ls-remote` of the private remote for `scenario-runner` printed `5051ddd365ca356c70c310de6e019cc5ba7a84f4 refs/heads/scenario-runner` after the push.

| Sha | What |
|---|---|
| `02536a4e3300ce0a8fbeb4f8290c6c3b67a70a6a` | the tip the earlier phases ended on (P3b hash fixes `e4455c551`, P4 driver `b86553701`, S1/S2); the proof runs below use it plus the next commit |
| `5051ddd365ca356c70c310de6e019cc5ba7a84f4` | `scenario-run --twice` (T1): the same scenario twice in one process, heap shifted by 64 allocations, clock origin moved from 2400 to 123457 ms, every checkpoint line and every event line compared, exit 3 on a difference. Tool only, no hash or engine change |

No engine or hash change was needed for any row below: the proof found nothing to fix.

## What was run (V)

Build (one at a time, `nice -n 19`, `ninja -j4`, through `tools/agentrun.sh sr-p5`): fresh worktree of the fork at the tip, `cmake -S . -B p5-build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, `ninja -j4 scenario-run d2d test_world_determinism test_sr_p3_statehash test_sr_p2_runner` (rc 0, 448 s). sha256 of the binaries used: `scenario-run` (with `--twice`) `1d38e6709ee5f095d5dbfe80e697e30766c0d10ee2505d21e8d4d878baaf64ec`, `d2d` `f9178f4806ec689f3a613ffc1f31466590623690d3938fb65254a2b0ca3f4162`. Host: the worker host, 16 cores, load 3 to 10 during the runs, owner's desktop in use (nothing of it touched; no game, no GUI). Address space randomisation was on (`/proc/sys/kernel/randomize_va_space` = 2). Game data read only from the lab data directory.

Scenarios (`d2d.scenario/1`, written by a short generator kept in the lab work area, not in this repo; 3300 ticks, `checkpoint_every` 25 = 132 checkpoints, hero seed fixed):

| File | sha256 of the file | Content |
|---|---|---|
| `p5a.json` | `a5c362d79fbc585d7ba5e49a819660a7225fd1fe294c5021b5e1a9bae74895b1` | Barbarian (class 4), map seed 3, start Blood Moor, `goto` cell (68,29), `set_level` 12, 6 `zombie1` and 6 `fallen1` spawned, a `hax` given; a `move` every tick (held button) walking Blood Moor to the Den of Evil and back (legs at ticks 0, 400, 900, 1500, 2100, 2700). Level changes seen in the event log: Blood Moor to the Den at tick 480, back at 900 and again later (V: `level_changed` event lines). Hits, hurt and death events: 51 event lines |
| `p5b.json` | `cf2f943e9b866dcaeb6f21f3977124d78690859471608ac760e57901a75b9afa` | Sorceress (class 1, expansion), map seed 12345, `rng_seed` 777, Cold Plains, level 24, Fire Bolt level 12, 18 spawned monsters (8 `fallen1`, 6 `skeleton1`, 4 `zombie1`), 18 Fire Bolt casts 45 ticks apart: missiles, hits, kills and drops, 70 event lines. No level change in this file |

The plan asks for the maintainer's content plus a level change and a return in one scenario; here that is split over two files (`p5a` level change, `p5b` missiles, drops). U: one file with both was not made.

## T1 in-process twice: GREEN (V)

```
D2_MPQ_DIR=<data> scenario-run p5a.json --twice     # and p5b.json
```
Both: `twice identical t0 2400 vs 123457, 132 checkpoints, 51 events` (p5a) and `... 70 events` (p5b), exit 0: every H line (fnv, sha256, rounded, monsters) and every event line equal between a first run and a second run in the same process with the heap shifted and the clock origin moved. Event digest of the first run: p5a `6e638655aa939b74f0a4c1b764cca7081c5bf6fd3c438afa1bc5e482f950ff23`, p5b `e49b1e9ea41140fbc3a23c6ebebc8433c26fef8c46e483d5f37170fbad6d7732`. Also run: the fork's own `test_world_determinism` and `test_sr_p3_statehash` are built (see T7 section for their run).

## T2 five separate processes at once: GREEN (V)

`p5-run5.sh` (lab work area): five `scenario-run FILE --events OUT_N` processes started together, each with its own `HOME` and working directory, address randomisation on, nice 19, 17, 12, 5 and 0, the fifth pinned to one core with `taskset -c 3`; the `H`, `events` and `done` lines go to `OUT_h_N.txt`.

| File | the five `H`/`events`/`done` files | the five event files | exit codes |
|---|---|---|---|
| p5a | all five sha256 `b94887dabe619375464b660ee8aaf7b067d24fc93e90c40dffdfb33cd8371a76` | all five `6e638655aa939b74f0a4c1b764cca7081c5bf6fd3c438afa1bc5e482f950ff23` | 0 0 0 0 0 |
| p5b | all five `d07e266dbb72e79d6c29197cea3019e813724e783051f87706bd544a3deb0c66` | all five `e49b1e9ea41140fbc3a23c6ebebc8433c26fef8c46e483d5f37170fbad6d7732` | 0 0 0 0 0 |

132 H lines, 132 distinct state hashes per file (the state moves at every checkpoint, so "equal" is not a constant).

## T3 controls that differ and name the first tick: GREEN (V)

Ten files (base and four controls per scenario, `checkpoint_every` 1, so the first differing tick is exact): `t3gen.py`. First, the base at every tick agrees with the T2 run at every 25 ticks on all 132 common ticks (the checkpoint interval does not change a hash). First differing tick = number of ticks run when the first H line differs:

| Control | p5a | p5b |
|---|---|---|
| map seed plus one | differs from tick 1 (first event differs: a different first hurt event) | differs from tick 1 |
| `rng_seed` (p5a: op added with 1; p5b: 777 to 778) | differs from tick 1 | differs from tick 1 |
| one command one tick later (p5a: the leg change at tick 400 moved to 401; p5b: the fifth cast 210 to 211) | **first differing tick 401** (events: 62 against 51) | **first differing tick 211** (event line 218 against 217) |
| one setup value changed (`set_level` 12 to 13, 24 to 25) | differs from tick 1 | differs from tick 1 |

Reading: a changed seed or setup value changes the state at the first tick (it is in the world from the start); a command moved by one tick differs exactly at the moved tick. Finding (V): `hero.seed` (the hero's own `seed` key) alone changed nothing in p5a (identical H lines at all 3300 ticks) so it is not the "RNG seed plus one" control; the `rng_seed` op is. U: what `hero.seed` seeds (probably the name or a value the world tier does not use).

## T4 repeated under load: GREEN for load, NOT RUN for "a second day" (V / U)

`p5-load.sh`: 10 CPU burners at nice 10 (bounded 240 s) started 3 s before T2 for both files again (tags `t4_`): load average 1 min 7.0 at the start and 7.7 after (the box was also in use by other work). Result: p5a and p5b again all five identical and byte-equal to the T2 values above (H files `b94887da...` and `d07e266d...`, events `6e638655...` and `e49b1e9e...`). The plan says "on a second day": this agent has one day (2026-12-18); the second-day repeat is NOT RUN (U). The commands are above; run `p5-run5.sh` again tomorrow and compare with the T2 sha256.

## T5 session tier, five headless runs at once: GREEN (V)

`p5-sess5.sh`: five `d2d --scenario FILE --data <data> --scenario-events OUT_N` processes at once (`SDL_VIDEODRIVER=dummy`, `SDL_AUDIODRIVER=dummy`, each its own `HOME` and `D2D_USER_DIR`, nice 19, 17, 12, 5, 0, the fifth pinned with `taskset -c 5`), 3300 ticks each, about 11 s wall for five.

| File | five H/events/done files | five event files | exit codes |
|---|---|---|---|
| p5a (map seed 3) | all five `f33053285f43c04217dbe40a42834813bf2a0026e0412a160e4f0032f124f129` | all five `21790d75b9066c9411a18a4120e0e3b896a110418492cdaa1e75d258b0826f91` (42 lines) | 0 0 0 0 0 |
| p5a, map seed 4 (negative control) | all five `bca5adbffff124ef13ee94bd15ba2209cf7706b827ef12efcc8ed923fc4ed2dc` | all five `882c5f4abe5875535698553cc410512ad8343b498629b2dc3e82bc92cb75c1cf` | 0 0 0 0 0 |
| p5b (Fire Bolt, unit ids from the world tier) | all five `bcf6ba26d33f7da74cb251b1804f83eacdadeada0968acffabc7eeef55fd7725` | all five `3f49ae9367f6422012e2bf1cab45e38c846dbdec8d109b2c3921cf2e4a9874ca` (68 lines) | 0 0 0 0 0 |

132 distinct hashes per file; map seed 4 differs from seed 3. "Same as T2" does not hold across tiers and is not claimed: the session tier hash differs from the world tier hash for the same file (known, sr-p3b-hashfix: item seeds and quest clock; the plan's fallback "session against session, world against world" stands). The session-tier event log has fewer lines than the world tier (42 against 51, 68 against 70): it logs the combat journal and derived events only (sr-p4-driver finding 3).

## T6 five same-seed full-bot runs of 10,000+ ticks

RESULT_T6

## T7 memory checker

RESULT_T7

## Limits (U)

One host, one binary build, cross-host identity not claimed (plan R4). Second-day repeat not done. The two scenarios cover Act 1 only. The hash fields listed as "Left" in sr-p3b-hashfix are still outside the hash (the quest records beyond Act 1 and the other named members), so "identical" means identical on what the hash covers; the Opus review of this proof (card AC 2) has not been run.
