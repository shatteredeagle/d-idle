# dx-fkhash8: the state hash covers the upstream members the line merge skipped

> status: current, 2026-12-22 (card fkhash8, TASK-75384). Follow-up of fkline (TASK-75128). Fork code and the fork doc are in the private fork only (GPL); this file is the record. Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commit cited (private remote only)

Branch `didle/line-20261219` on the private d2d fork remote. Before: `d743b4336a58e84fbabab2414f484aebe0b609b4` (fkline's tip, merged upstream 564b44792). After: `16d447f3354e083db37af706185f33136d5c837f` (V: `git ls-remote` of the private remote printed this sha for `refs/heads/didle/line-20261219` after the push). The push was a fast-forward on the exclusive branch (new commit appended, nothing rewritten, no force); the `dx-devctl-option` branch still contains `d743b4336` (V: `git merge-base --is-ancestor`), so it stays valid. No public remote used.

## What was hashed (V)

The merge had raised the size guards of eight structs without hashing what upstream added. Now hashed in `components/scenario/statehash.cpp`, each with a mutation case in `tests/game/test_sr_p3_statehash.cpp` (76 new cases):

| Struct | Members | Where |
|---|---|---|
| UnitState | `jump` (the seven `rules::Toss` fields), `jump_step` | `put_unit`: so players' own units, NPC states, the merc and every pet's monster |
| Hero::Striker, SkillMove | `struck_by` / `killer` x and y; `from_x`, `from_y`, `took_off` | players section |
| Missile | `look` (row id), `clt_burn`, `motion` (position, velocity, toss, ahead), `light`, `clt_light_to`, `clt_hit_range`, `clt_frame`, `clt_launched`, `hit_count`, `heal` | missiles section |
| Hero | `conviction`, `merc_conviction`, `merc_holy_freeze`, `defense_bare`, `armor_pct`, `armor_override`, `merc_mana`, `merc_self_states`, `merc_blaze_subtile` | players section |
| Pet | `made_props` (nine ints), `made_attack_rate`, `gear`, `conviction` | players section |

`Fight::frame_crowd` is a pointer and stays excluded on principle. The sizes in the guards did not change (a hashed member adds no bytes). The fork's `docs/scenario-runner.md` section "Line 20261219" now lists the members as hashed.

## Red first, then green (V)

1. The 76 cases were added with the hashing absent: `test_sr_p3_statehash` failed with 76 `fnv changes` failures, one per new case, no other failure (so each case is seen RED before its member is hashed).
2. After the hashing: the first run failed the control "two runs differ at tick 216 in: missiles" (clock origin 2400 vs 123457). Cause: `Missile::clt_frame` is a client clock frame (`now_ms / 40`), so it moves with the clock origin. Fixed by writing it with `Stream::frame` (relative to the start's frame, -1 stays -1). Found by the existing clock-origin control, which is why it was not guessed.
3. Final: `test_sr_p3_statehash`: "624 mutation cases over 11 sections, 0 failures". `ctest -R "sr_|test_world_determinism"` on the rebuilt line (Release, `nice -n 19`, `ninja -j4`, one job at a time): test_sr_p1b_stepping, test_sr_p2_includes, test_sr_p2_json, test_sr_p2_runner, test_sr_p3_statehash, test_world_determinism, sr_sessiontick_d2d, sr_p4_scenario_d2d: 8 of 8 passed.

## Two-run determinism and the re-baseline (V)

Scenarios: the sr-p5 proof files `p5a.json` and `p5b.json` (sha256 in [sr-p5-proof.md](sr-p5-proof.md)), 3300 ticks, 132 checkpoints. Engines (sha256): old line binaries (tip `d743b4336`) `scenario-run` `77e4acf5c4809e479c94c86da7e075f60cdde9783109feda61f895ae15eeff11`, `d2d` `829abef59b2eae0b2a5e054fa46a6dc3aec70792015b60d5f82b24caf392ec6d`; new (tip `16d447f33`) `scenario-run` `89ef73a939c5a41c524cafa2059c833a6ce66b321f744fddb719deec53456f68`, `d2d` `44eef49abc43280a7235a9be2fe118499c2ca2de829b073911c28cb5bb83a358`. Each cell is the sha256 of the file of `H`, `events` and `done` lines of the run (two separate runs per cell; both runs of a cell were byte-identical).

| Tier, file | old (before hashing) | new (after hashing) | event file sha256, old = new |
|---|---|---|---|
| scenario-run p5a | `e14d2efa655a084043b2ea0523f55c15f3b1af63ee70be83195191600d1a9458` | `8c6871b5e87e74a8c0eab784043b3320f4ebe6152f4d2f49feca0ca120f63ac9` | `6e638655aa939b74f0a4c1b764cca7081c5bf6fd3c438afa1bc5e482f950ff23` |
| scenario-run p5b | `5f6bd02fa26883c4fb776566502e7c7524a1a54e8ad0bce989ada941fc8c3045` | `5daae6a4f8bd0547d6c9c4c2bb936f8769cdf71d544b985b5bb6dd72e89254bb` | `e49b1e9ea41140fbc3a23c6ebebc8433c26fef8c46e483d5f37170fbad6d7732` |
| d2d --scenario p5a | `0832a37bdc22aa56021cce7e0fd19580de0d7847c4d3ae74b2470587a63a6a25` | `5c69b92d547bb8ac784f7e1ee304755bdd760c23582292562a6259a184432f8d` | `21790d75b9066c9411a18a4120e0e3b896a110418492cdaa1e75d258b0826f91` |
| d2d --scenario p5b | `d141e7594febc77bbde5169bb802b7c37bb0fb0c14eecdde3d86e1afac9179f2` | `9fc6c3d3d43b3cd7a01459d7c690cbfd11232eb6be415e1b608e105f7e8c157e` | `3f49ae9367f6422012e2bf1cab45e38c846dbdec8d109b2c3921cf2e4a9874ca` |

- `scenario-run FILE --twice` (same process, heap shifted, clock origin 2400 vs 123457): p5a "twice identical ... 132 checkpoints, 51 events", p5b "... 70 events", exit clean, on the new binary.
- Why the digests moved: the fnv and sha256 columns of every `H` line now include the new members, so every line changes (first p5a line, tick 25: fnv `f16d30cb3059d878` to `b5636b0d8cadd178`; last, tick 3300: `6145808732557251` to `8f84381757b39109`). The two other columns of the `H` line (the maintainer's rounded hash and the monster hash) are unchanged (tick 25: `81f0e552268de4c5`, `20` before and after), and all four event files are byte-equal to the old ones and to the sr-p5-proof values (events `6e638655...`, `e49b1e9e...`, `21790d75...`, `3f49ae93...`): the hash moved, the simulation did not. That the old (pre-hash) event digests equal the sr-p5-proof's recorded values is a further check that the line merge did not change the proof scenarios.
- The old `H`-file digests differ from the sr-p5-proof's `b94887da...` / `d07e266d...` already before this change (the line merge and the sessiontick work moved them); the proof's earlier values are history, the table above is the baseline on line 20261219.

## Acceptance criteria

1. Hashed, a mutation case each, pushed to the private remote the same day: done (V, above).
2. Two-run identity on the new hash: done (V: `--twice`, and two separate runs per cell byte-identical).
3. Re-baseline with old digest, new digest, why: this file (V), citing `16d447f33` shown by `git ls-remote`.
4. Live check (scenario-run twice on the rebuilt binary, mutation cases): done on the worker host with the headless runner and the unit mutation cases, no game and no instance (the runner is the fork's offline scenario runner). Not tested: five parallel processes under load (the sr-p5 T2/T4 shape) on the new hash.

## Limits (U)

- `Missile::frame` (the server burst frame) is hashed raw (`now_ms / 40`) in the existing int list, while `clt_frame` needed the relative form. The control does not fail on it for the sr-p5 scenarios, so it is U whether a scenario with a monster-fired burst missile would differ between clock origins: a candidate for one more mutation or origin control, not changed here.
- Mutation cases poke one value of a composite (`BossAura`, `MonProps`, `Toss`): every field has a case except `Missile::motion.position[0, 2]` and `velocity[0, 1]` (one index each; the loop writes all of them).
