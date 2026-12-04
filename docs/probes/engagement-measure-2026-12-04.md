# Engagement fix, before/after on the Mac lab (card engagemeasure, 2026-12-04)

> status: measured (direction only, CHEATED/IMPOSSIBLE setup rows). Runs the measurement of card engagefix (its probe doc `engagement-fix-2026-12-04.md`, section 4, decision rule written there first). Tags: V = verified by a named file or command, S = derived, U = not verified.

## 1. Result in plain words
Direction only, 8 seeds per class and arm, 32 runs, all GREEN, no death, `writes after start: 0`, tier kit read back as worn in every run.

- **Paladin.** The fix does what it was written for on one thing: the hero switches target far less (23.5 switches per run before, 7 after; fewer on 8 of 8 seeds). Everything else is within noise: kills per minute 12.0 vs 11.4, fights ended with hostiles left 1.6 % vs 0 %, idle with hostiles 71 s vs 63 s, first attack after 2.4 s vs 2.2 s. The one metric the rule requires not to get longer, the time to the 10th kill, is 4.6 s longer (51.8 s vs 56.4 s; longer on 6 of 8 seeds).
- **Sorceress.** Fights that end with hostiles still around fall from 16.8 % to 4.3 % (lower on 8 of 8 seeds) and target switches from 21.5 to 8.5 per run (8 of 8). The time to the 10th kill is longer (55.5 s vs 70.4 s; 4 seeds longer, 4 shorter), and targets dropped rise from 0 to 2.5 per run because the new requeue counts as a drop (by design, before there was no requeue).
- **Rule applied literally: no improvement is claimed.** Paladin fails on `ttc10`; Sorceress fails on `ttc10` and `dropped`. The card result is "no change in speed, less thrashing (target switches down by two thirds in both classes, fewer fights ending with hostiles left for the Sorceress)". Neither class died more (0 deaths in all 32 runs).
- **Which change does it (knob-off arms, same seeds, 8 per cell):** the `commit` profile block (target stickiness, adjacent-first, requeue) is the whole effect: with it removed the numbers return to the before arm (switches 21 and 21.5, Sorceress left 20 %, dropped 0) and the time to the 10th kill is back to 49.8 s (Paladin) and 57.3 s (Sorceress). `bot.holdEngaged` helps the Sorceress (off: left 11 % vs 4.3 %, walk-round endings 4.5 % vs 1.5 %) and is neutral for the Paladin. `bot.yieldStaleRounds`/`bot.yieldMaxRounds` and `melee.backOff: contact` change nothing measurable in this row (arm identical to "after" in kills, left, switches; V: the fight.tick lines of the 16 Paladin runs of the two main arms carry `backoffs=0` in all 440 ticks, so the back-off never fired; only 5 of 215 after-arm fight ticks ended by the 4 s walk round, and the old 2/10 rounds changed none of the counts). So the slower start is a cost of the stickiness, the thrash saving is its gain; the hand-over knobs and the back-off are not exercised by this arena (their tests are the offline ones).
- **Noise floor of `ttc10`:** it is read from the wall-clock stamp of log lines against virtual ticks, so it moves by about 1 s (median) and up to 10 s between two runs of identical behaviour (arms ka and nb equal "after" in kills on 6 to 7 of 8 seeds). A 4.6 s Paladin difference is therefore not clearly beyond noise; the Sorceress 15 s is, and it disappears without the commit block.
- U (not tested): why stickiness delays the 10th kill (guess: the hero keeps swinging at a committed target while a nearer one waits); and whether the thrash saving shows up in boss or roam play. Not a gate, no claim beyond this arena.

## 2. Controls (docs/process/variable-control.md, section 1)
| # | Control | Value |
|---|---|---|
| 1 | Claim | Direction only: does the engagefix code (target commitment, pack-fight stale rounds, engagement hold, melee back-off held in contact, loot deferral) change the engagement metrics of a pack fight at clvl 10 against the commit before it. Never a gate. Label: CHEATED/IMPOSSIBLE setup (level, tier kit, spawns written before the start). |
| 2 | Measured event | The row runs its 8 virtual minutes (`farm:Blood Moor`); no death (`^character died` max 0). A run that does not finish is BLOCKED or VOID, not a fail. |
| 3 | Hero entry state | `hero_profile: played` clone of the corpus hero, `level` 10 written, tier kit `<class>/T10` worn (V: the runner reads the worn set back; `worn_start_ok: true` in every result file), 2000 gold, belt of 4 `hp1`, 8 Fallen and 2 Fallen Shamans spawned beside the hero, Blood Moor. |
| 4 | Gear and supply | Fixed tier kit only, nothing from drops. The tier staging empties the pack (V: `debug clearinv` in the setup ledger), so the potions the engagefix rows put in the pack never arrived and the runner's potion self-check refused the first runs (BLOCKED `selfcheck: potions`); see section 5. |
| 5 | Seeds | 800 to 807 (key `engagement` of `data/seeds/heldout.json`), one run per seed, class and arm; n = 8 per cell, replays not used. |
| 6 | Code and engine | BEFORE: origin/main at the start of the work (`30fc623f8`) plus branches `agent/maclab` (tip `dc5a7eea0` of that day) and `agent/fighttrace` (`3f8181f9b`, the engage journal for `d2why -fights`), plus the engagefix DATA files (rows, tiers, seeds, stats script) and the harness fixes of section 5. AFTER: the same tree plus `agent/engagefix` (`cedbad417`). The only difference is the engagefix code (21 files, 867 insertions in internal/bot, internal/combat, internal/env, cmd/d2bot, internal/d2dcombat and the profile data). Engine: the Mac lab engine record (V: same `d2d_sha256` 1b55cc76b8b5 in every result). Bot binaries built per job with `-trimpath -buildvcs=false`. |
| 7 | Clock and host | 8 virtual minutes per run, accelerated lab slots (pace 12 to 32x, recorded per result in `prov.pace`), two runs at once per job, host role `mac-m4`, shared with other jobs; the M4 load was 10 to 27 during the runs (S: status line), so wall time varies and virtual time does not. |
| 8 | Judge | The runner (`d2scenario run`): GREEN needs the fight loop to have run, no death, `no_writes`. All counted runs are GREEN, `writes after start: 0` (V: `no_writes` assert in every result file). |
| 9 | Can fail | The rows have a red path (death, no fight loop). U: no known-bad commit was run against them. |
| 10 | Decision rule | Written before the run in engagefix section 4 (copied in section 3 below), applied unchanged. |

Which arm ran which code is proven by the bot log, not by the result's `bot_sha256` (section 5, finding 1): the line `loot deferred` exists only in the engagefix code.

## 3. Decision rule (from engagefix section 4, applied literally)
An improvement is claimed for a metric only when the median over the 8 seeds moves in the intended direction in BOTH classes (`left_pct` and `timeout_pct` at most the before value, `dropped` not higher, `ttc10` not longer) and the arena hero did not die more often. Otherwise the result is "no change".

## 4. Tables
### 4.1 Before and after, medians over seeds 800 to 807 (the rule uses medians)

**Paladin**

| metric | before | after | seeds with after lower / higher |
|---|---|---|---|
| time to 10th kill (virtual s; from the first tick of the run) | 51.75 | 56.35 | 2 / 6 of 8 |
| kills per virtual minute | 11.99 | 11.38 | 5 / 2 of 8 |
| kills per run | 96.0 | 91.0 | 5 / 2 of 8 |
| fights ended with hostiles left (%) | 1.55 | 0.0 | 3 / 1 of 8 |
| fights ended by the 4 s walk round (%) | 0.0 | 0.0 | 0 / 3 of 8 |
| targets dropped (45/12 s ignores + requeues) | 0.0 | 0.0 | 0 / 0 of 8 |
| idle with hostiles (s per run, d2why -fights) | 70.9 | 62.6 | 5 / 3 of 8 |
| first-attack latency (s, median of fights, d2why) | 2.42 | 2.24 | 2 / 4 of 8 |
| target switches per run (d2why) | 23.5 | 7.0 | 8 / 0 of 8 |
| deaths (share of runs) | 0.0 | 0.0 | 0 / 0 of 8 |

**Sorceress**

| metric | before | after | seeds with after lower / higher |
|---|---|---|---|
| time to 10th kill (virtual s; from the first tick of the run) | 55.5 | 70.4 | 4 / 4 of 8 |
| kills per virtual minute | 8.57 | 8.25 | 6 / 2 of 8 |
| kills per run | 68.5 | 66.0 | 6 / 2 of 8 |
| fights ended with hostiles left (%) | 16.8 | 4.25 | 8 / 0 of 8 |
| fights ended by the 4 s walk round (%) | 1.5 | 1.45 | 4 / 3 of 8 |
| targets dropped (45/12 s ignores + requeues) | 0.0 | 2.5 | 0 / 8 of 8 |
| idle with hostiles (s per run, d2why -fights) | 122.25 | 127.9 | 5 / 3 of 8 |
| first-attack latency (s, median of fights, d2why) | 1.52 | 1.52 | 2 / 4 of 8 |
| target switches per run (d2why) | 21.5 | 8.5 | 8 / 0 of 8 |
| deaths (share of runs) | 0.0 | 0.0 | 0 / 0 of 8 |

### 4.2 The rule, line by line (intended direction in BOTH classes)

| metric | Paladin | Sorceress |
|---|---|---|
| `left_pct` at most before | 0 vs 1.55: ok | 4.25 vs 16.8: ok |
| `timeout_pct` at most before | 0 vs 0: ok | 1.45 vs 1.5: ok |
| `dropped` not higher | 0 vs 0: ok | 2.5 vs 0: NOT ok (requeues count as drops) |
| `ttc10` not longer | 56.35 vs 51.75: NOT ok | 70.4 vs 55.5: NOT ok |
| arena hero did not die more often | 0 vs 0: ok | 0 vs 0: ok |

Verdict by the written rule: no improvement claimed (no change in speed). The switch and left-hostiles gains are reported as observations, not as a claim of the card.

### 4.3 Knob-off arms (bisect), medians over 8 seeds, same seeds, same engine, same rows

Arms: `ka` = `bot.yieldStaleRounds` 2 and `bot.yieldMaxRounds` 10 (the old values, row `trigger.knobs`); `kb` = `bot.holdEngaged` 0 (also switches the loot deferral off); `nc` = the profile `commit` blocks removed from all rows (tree with the data edit, no code change; also removes the requeue); `nb` = `melee.backOff` removed (Paladin only, the Sorceress rows have none).

**Paladin**

| arm | n | ttc10 | kills/min | left % | timeout % | dropped | idle s | switches |
|---|---|---|---|---|---|---|---|---|
| before | 8 | 51.75 | 11.99 | 1.55 | 0.0 | 0.0 | 70.9 | 23.5 |
| after (all on) | 8 | 56.35 | 11.38 | 0.0 | 0.0 | 0.0 | 62.6 | 7.0 |
| old yield rounds 2/10 | 8 | 51.95 | 11.38 | 0.0 | 0.0 | 0.0 | 62.6 | 7.0 |
| holdEngaged 0 | 8 | 52.65 | 11.24 | 0.0 | 0.0 | 0.0 | 67.65 | 5.5 |
| commit block removed | 8 | 49.8 | 11.56 | 0.0 | 0.0 | 0.0 | 63.95 | 21.0 |
| melee backOff removed | 8 | 51.85 | 11.38 | 0.0 | 0.0 | 0.0 | 62.6 | 7.0 |

**Sorceress**

| arm | n | ttc10 | kills/min | left % | timeout % | dropped | idle s | switches |
|---|---|---|---|---|---|---|---|---|
| before | 8 | 55.5 | 8.57 | 16.8 | 1.5 | 0.0 | 122.25 | 21.5 |
| after (all on) | 8 | 70.4 | 8.25 | 4.25 | 1.45 | 2.5 | 127.9 | 8.5 |
| old yield rounds 2/10 | 8 | 74.95 | 8.25 | 4.25 | 1.45 | 2.5 | 127.9 | 8.5 |
| holdEngaged 0 | 8 | 69.8 | 7.92 | 11.0 | 4.5 | 2.5 | 119.5 | 6.0 |
| commit block removed | 8 | 57.3 | 9.12 | 20.05 | 0.0 | 0.0 | 137.45 | 21.5 |

The knob-off arms are 56 further runs, all GREEN with `writes after start: 0` (V: result files of the jobs). The `ka` arm is identical to "after" in the counts, so it doubles as a noise sample for `ttc10` (section 1).

### 4.4 Per run, main arms

| class | seed | arm | kills | ttc10 s | left % | timeout % | dropped | idle s | first atk s | switches |
|---|---|---|---|---|---|---|---|---|---|---|
| Paladin | 800 | after | 96 | 63.8 | 0.0 | 2.9 | 0 | 77.8 | 2.72 | 7 |
| Paladin | 800 | before | 97 | 58.5 | 3.1 | 0.0 | 0 | 73.9 | 2.0 | 38 |
| Paladin | 801 | after | 101 | 43.4 | 3.2 | 3.2 | 0 | 57.9 | 2.0 | 5 |
| Paladin | 801 | before | 100 | 43.1 | 3.4 | 0.0 | 0 | 61.9 | 1.88 | 28 |
| Paladin | 802 | after | 83 | 58.1 | 0.0 | 0.0 | 0 | 71.3 | 1.88 | 4 |
| Paladin | 802 | before | 63 | 59.5 | 0.0 | 0.0 | 0 | 50.9 | 2.6 | 16 |
| Paladin | 803 | after | 111 | 56.1 | 12.0 | 12.0 | 0 | 88.0 | 2.6 | 7 |
| Paladin | 803 | before | 111 | 47.1 | 3.4 | 0.0 | 0 | 78.1 | 2.48 | 30 |
| Paladin | 804 | after | 77 | 53.0 | 0.0 | 0.0 | 0 | 56.9 | 1.88 | 7 |
| Paladin | 804 | before | 78 | 52.4 | 0.0 | 0.0 | 0 | 58.4 | 1.88 | 23 |
| Paladin | 805 | after | 105 | 56.6 | 0.0 | 0.0 | 0 | 66.5 | 2.36 | 8 |
| Paladin | 805 | before | 111 | 51.1 | 3.7 | 0.0 | 0 | 73.0 | 2.36 | 23 |
| Paladin | 806 | after | 78 | 61.0 | 0.0 | 0.0 | 0 | 58.7 | 2.72 | 9 |
| Paladin | 806 | before | 95 | 62.0 | 0.0 | 0.0 | 0 | 75.4 | 2.6 | 22 |
| Paladin | 807 | after | 86 | 46.9 | 0.0 | 0.0 | 0 | 58.4 | 2.12 | 5 |
| Paladin | 807 | before | 90 | 45.5 | 0.0 | 0.0 | 0 | 68.8 | 2.6 | 24 |
| Sorceress | 800 | after | 72 | 88.4 | 6.2 | 3.1 | 5 | 126.8 | 1.52 | 10 |
| Sorceress | 800 | before | 63 | 91.9 | 13.3 | 0.0 | 0 | 122.3 | 1.52 | 21 |
| Sorceress | 801 | after | 60 | 65.8 | 4.8 | 0.0 | 3 | 131.0 | 1.96 | 12 |
| Sorceress | 801 | before | 71 | 58.0 | 20.0 | 3.3 | 0 | 122.2 | 1.4 | 16 |
| Sorceress | 802 | after | 60 | 75.5 | 8.3 | 4.2 | 2 | 127.9 | 1.4 | 9 |
| Sorceress | 802 | before | 66 | 49.7 | 10.7 | 0.0 | 0 | 98.3 | 1.52 | 14 |
| Sorceress | 803 | after | 84 | 87.0 | 8.3 | 4.2 | 3 | 139.6 | 1.6 | 9 |
| Sorceress | 803 | before | 89 | 52.7 | 27.3 | 0.0 | 0 | 186.8 | 1.52 | 40 |
| Sorceress | 804 | after | 56 | 53.2 | 2.9 | 2.9 | 2 | 87.1 | 1.52 | 6 |
| Sorceress | 804 | before | 51 | 54.2 | 21.2 | 3.0 | 0 | 103.2 | 0.92 | 23 |
| Sorceress | 805 | after | 85 | 49.0 | 3.3 | 0.0 | 3 | 127.9 | 1.88 | 8 |
| Sorceress | 805 | before | 97 | 51.4 | 11.1 | 0.0 | 0 | 144.2 | 1.72 | 25 |
| Sorceress | 806 | after | 73 | 57.4 | 3.7 | 0.0 | 1 | 129.1 | 1.32 | 6 |
| Sorceress | 806 | before | 80 | 56.8 | 18.8 | 3.1 | 0 | 176.1 | 1.4 | 22 |
| Sorceress | 807 | after | 59 | 75.0 | 0.0 | 0.0 | 2 | 98.0 | 1.52 | 8 |
| Sorceress | 807 | before | 64 | 79.8 | 14.8 | 3.7 | 0 | 115.0 | 1.52 | 11 |


## 5. Problems with the harness (all worked around in scratch trees, nothing of engagefix was edited)
1. **The Mac runner shares one bot build directory between jobs (found by a contaminated run).** `tools/mac/pg-mac.sh` sets `PG_DIR=$ML/pg` unconditionally, so every job (and every other agent's job) builds `d2bot` into the same `~/maclab/pg/bin` and replaces the binary under a running job; the result's `prov.bot_sha256` is read when the result is written, so it can name the other arm's binary. V: in the first overlapping jobs the Sorceress run of directory `before-801` ran the engagefix code (17 `loot deferred` lines, a line that exists only in the after code) and the runs of `after-801` carried the before sha. That run was discarded and rerun; the Paladin run next to it and all other runs agree with their arm. Worked around in the scratch trees by `export PG_DIR=$RUN/pg` (one line, per job); every run counted here was checked by the marker (arm "after" iff `loot deferred` is in the bot log, except the knob arms): 0 mismatches. Fix belongs to agent/maclab (a per-job `PG_DIR`).
2. **The engagefix rows were BLOCKED as shipped (3 attempts).** (a) Paladin: `selfcheck: potions`: the gear tier staging empties the pack (`debug clearinv`, V in the setup ledger) after the row's `items`, so the 8 `hp1` and 4 `mp1` never stay and the floor of 16 potions fails. (b) The belt of a tier kit has 4 boxes (V: `debug give mp1 belt 4: no belt box`). (c) Sorceress: `item equip 32 3: requirements level, strength or dexterity too low`: Leather Armor needs 15 Strength and the hero at level 10 has less. Scratch fix, identical in both arms: rows with `items: []` and `belt: [hp1 x4]` (so the hero has 4 health potions and the kit's town portal, no pack potions), and a `stats` move in `data/gearTiers/sorceress.json` T10 (`ene` to `str`, min 15; a ledgered SETUP stat write before the start, the same mechanism T18 uses for Greyform). The owner of the rows should adopt both (or the rows are BLOCKED for every runner).
3. **The command in engagefix section 4 does not run seeds 800 to 807.** `-seed 800 -repeat 8` is 8 replays of seed 800 (and `-repeat` overwrites the trace of the previous replay). Used one job per seed (`-id engage.pack. -seed N -parallel 2`, both classes in one job).
4. **`engagement_stats.py` `ttc10` is negative** on these runs: the first `combat fight.tick` is logged when the fight ends, after its kills. Used here: virtual seconds from the first `tick` line of the run to the 10th `combat kill` (includes the walk to the pack and the first engage). The same script's `left_pct`, `timeout_pct`, `dropped` are as written; `idle` and `switches`, `first attack` come from `d2why -fights -json` of agent/fighttrace (idle = idle share times fight time). Noise of `ttc10`: section 1.
5. **Admission.** The M4 was loaded by other jobs (load 10 to 27 on 10 cores, 0 to 4 slots taken by others); `labmac.sh run` passed its check and `pg-mac.sh` often refused a moment later (`NO: load1 ... > 2.0`, rc 75, nothing started). About 60 submissions were retried by a bounded script; admission control itself was not bypassed. The runs took about 2 to 3 wall minutes per pair at pace 11 to 32x.
6. `-class Paladin` does not filter by row id: with `-id engage.pack.` the Sorceress row of the same seed is started and BLOCKED (class mismatch); the `nb` arm used `-id engage.pack.paladin`.
7. Branch tips moved after the trees were built: `agent/maclab` and `agent/fighttrace` have newer commits than the ones merged here (`dc5a7eea0`, `3f8181f9b`); neither was on origin/main when the runs were done, and the measured code paths (engage journal lines, labmac dispatch) are the ones named in section 2.

Scratch commits (local branches, not pushed, not part of this branch): before `657317eb7`, after `1f75e1f69`, knob rows `3a2a6c8cb`, commit block removed `ba362e704`, back-off removed `3cd7e589c`. Raw results stay on the Mac under the job directories and in the local copy of the fetched runs; nothing private is in this file.
