# Engagement tuning: Sorceress commit rows (card engagetune, 2026-12-04)

> status: measured (direction only, CHEATED/IMPOSSIBLE setup rows, never a gate). Follows docs/probes/engagement-measure-2026-12-04.md (branch agent/engagefix). Tags: V = verified by a named file or command, S = derived, U = not verified.

## 1. Result in plain words (per-arm table first)
Medians over 8 seeds of the row `engage.pack.sorceress`, Mac lab, all runs GREEN, 0 deaths, `writes after start: 0`. `before` = origin/main without engagefix, `after` = engagefix as shipped, `tuned` = after plus `killFirstReach 20` in the four Sorceress commit blocks.

| arm | seeds | time to 10th kill (s) | kills/min | hostiles left (%) | target switches/run | dropped (45/12 s ignores) | requeued |
|---|---|---|---|---|---|---|---|
| before | 800-807 | 55.3 | 8.50 | 16.8 | 21.5 | 0 | 0 |
| after | 800-807 | 70.75 | 8.25 | 4.25 | 8.5 | 0 | 2.5 |
| **tuned** | 800-807 | **56.55** | 7.50 | **3.9** | **7.5** | 0 | 2.5 |
| before | 808-815 (holdout) | 67.7 | 8.24 | 13.15 | 20.5 | 0 | 0 |
| after | 808-815 | 71.4 | 7.44 | 8.55 | 6.5 | 0 | 2.5 |
| **tuned** | 808-815 | **58.85** | 8.31 | 10.15 | 7.0 | 0 | 2.5 |

- **The Sorceress commit rows are tuned with one data field: `killFirstReach 20`** (subtiles; the kill-first bonus for a shaman only applies within 20 of the hero; the Paladin rows already had 4). On the owner's seeds the time to the 10th kill is back within 1.3 s of the before arm (56.55 vs 55.3; the measured noise of this number is about 1 s up to 10 s), hostiles-left stays under the after value (3.9 vs 4.25), switches 7.5 (after 8.5).
- **Holdout seeds 808-815 (a second, unseen set, same arms): ttc10 58.85 vs before 67.7 and after 71.4, but hostiles-left 10.15 is above after (8.55; below before 13.15), switches 7.0 vs 6.5.** So the claim "hostiles-left at or below after" holds on 800-807 and misses by about one fight in the holdout. Say it as: the tuned arm keeps most of the after gain (left 13 to 10 percent, switches 20.5 to 7) and loses the slowdown.
- **Not clean:** per seed the tuned time to the 10th kill is below the before arm on only 4 of 8 seeds in each set. The median moves because on seeds where a shaman starts far behind the pack (V: d2why on the after run of seed 800, first fight: target acquired Fallen Shaman at 26 subtiles, preempted "no shot") the hero no longer walks to it first; on 5 seeds the tuned arm equals after. Kills per minute are lower by about 1 on 800-807 (7.5 vs 8.5) and equal on the holdout (8.31 vs 8.24): not resolved, within the same spread as the other arms (7.2 to 9.4). U: why.
- **Requeues are not drops.** `dropped` is 0 in every arm now (only the 45 s and 12 s ignores count); requeues are their own column. The 2.5 per run in the owner's table were requeues.
- **Paladin rows unchanged** (same data, tuned = after, kills 91 and switches 7.0 identical per seed): ttc10 before 48.35, after 51.75, tuned 52.25 (+3.4 s after vs before, within noise as before), kills/min 11.99 / 11.38 / 11.38, left 1.55 / 0 / 0, switches 23.5 / 7 / 7. Same run twice with identical behaviour differs by 0.5 s (after vs tuned) in this job, 4 s against the number of the first measure.

## 2. Controls (docs/process/variable-control.md, section 1)
| # | Control | Value |
|---|---|---|
| 1 | Claim | Direction only: does one Sorceress `commit` field remove the ttc10 slowdown of engagefix while keeping its gains. Never a gate. CHEATED/IMPOSSIBLE setup (level, tier kit, spawns written before the start): never evidence about balance. |
| 2 | Measured event | 8 virtual minutes `farm:Blood Moor`, no death. |
| 3 | Hero entry state | As the measure doc: played clone, level 10, tier kit `Sorceress/T10` worn (readback), 4 hp1 belt, 8 Fallen and 2 Fallen Shamans, same in all arms. |
| 4 | Gear and supply | Same scratch row fix in all arms as the measure (rows with `items: []`, belt of four, T10 str 15; the owner's rows are BLOCKED as shipped, see the measure doc section 5, item 2; to be adopted by the row owner). |
| 5 | Seeds | 800-807 (owner), 808-815 (holdout, a scratch copy of the rows with other seeds; not registered in data/seeds/heldout.json), one run per seed and arm. |
| 6 | Code | Arm trees are scratch branches off engagefix (`6bce63fd5`) plus maclab, fighttrace and the row fixes (before `657317eb7`, after `1f75e1f69`, tuned `a3ae1cef7`); arms differ only in `profiles.json` Sorceress commit blocks except before. Arm proven per run by the log line `loot deferred` (after-code arms 8 of 8 logs, before 0 of 8; V: counted per arm by the harvest script). Per-job `PG_DIR` (no binary swap under another job, V: maclab tip). |
| 7 | Host | Mac lab M4, shared with other agents (load 10 to 20), one job at a time (3 runs at once); virtual time, so load changes wall time only. |
| 8 | Judge | The runner (GREEN: fight loop ran, no death, `no_writes`), numbers from `tools/provingground/engagement_stats.py` (fixed in this card) and `d2why -fights -json` for switches. |
| 9 | Can fail | Rows have the death and no-fight-loop red path; the stats are a direction only. |
| 10 | Decision rule | Written before the tuned run (the owner's brief): ttc10 within noise of before, left and switches at or below after, dropped without requeues. Applied: 800-807 met, holdout met on ttc10 and switches (+0.5), left +1.6 points. |

## 3. One knob at a time (Sorceress, seeds 800-807, medians)
| arm | change vs after | ttc10 | kills/min | left % | requeued | switches |
|---|---|---|---|---|---|---|
| after | none | 70.75 | 8.25 | 4.25 | 2.5 | 8.5 |
| stickBonus 30 / 10 | stick 300 to 30 / 10 | 70.95 / 70.95 | 8.25 | 4.25 | 2.5 | 8.5 |
| minCommitMs 300 | 800 to 300 | 62.45 | 8.06 | 6.45 | 3.0 | n/a |
| no demote (demoteSec 0) | requeue off | 64.15 | 7.19 | 14.55 | 0 | n/a |
| adjacentDist 8 | new | 66.75 | 8.37 | 3.85 | 2.0 | n/a |
| killFirstReach 8 | new | 64.95 | 9.44 | 7.7 | 3.0 | n/a |
| killFirstReach 11 | new | 56.55 | 8.37 | 7.7 | 3.0 | n/a |
| killFirstReach 15 | new | 58.65 | 7.25 | 4.65 | 2.5 | 8.0 |
| killFirstReach 17 | new | 56.9 | 7.5 | 3.9 | 2.5 | 8.5 |
| **killFirstReach 20** | new | **56.55** | 7.5 | **3.9** | 2.5 | 7.5 |
| killFirstReach 25 | new | 55.35 | 7.93 | 3.75 | 2.5 | 8.5 |
| reach 15 + adjacentDist 8 | combo | 57.4 | 8.5 | 5.8 | 2.0 | n/a |
| reach 15 + minCommit 300 | combo | 58.7 | 8.55 | 5.05 | 2.0 | 8.0 |

- `stickBonus` does nothing measurable here: 30 and 10 give the same counts as 300 (V: kills, left, switches identical per run). The stickiness is carried by `minCommitMs` and the distance terms.
- `killFirstReach` is the lever: 17 to 25 is a plateau (ttc10 55 to 57, left 3.75 to 3.9); 20 is its middle, so the choice does not sit on an edge. Below 15 the left share rises (7.7 at 8 and 11). The `commit` requeue (demoteSec) is needed for the left gain (off: 14.55 percent).
- Not adopted: `minCommitMs` 300 (ttc10 helps, left worse), `adjacentDist` (left helps slightly, ttc10 no), the combos (no better than the single field).
- The mechanism of the remaining kills/min dip and the seed-by-seed variation is U; ttc10 is read from wall stamps against virtual ticks (noise 1 to 10 s).

## 4. Harness notes
- `tools/provingground/engagement_stats.py`: ttc10 now counts from the first `tick` line of the run (it was from the first `combat fight.tick`, a line logged when the fight ends, hence negative); requeues are a separate column `requeued` and no longer part of `dropped`. V: tested on a synthetic log (10th kill 37 s after the first tick). The journal (internal/journal/fights.go) never counted requeues as drops, so it needed no change.
- The Mac runner's shared d2bot build directory was already per job in the maclab tip (`PG_DIR=$RUN/pg`); each run's arm is checked by the `loot deferred` marker.
- Command per arm: `tools/labmac.sh run --ttl 3000 run -tier full -id engage.pack.sorceress -parallel 3` (the row's matrix gives seeds 800-807; no `-seed`/`-repeat`), holdout with `--sc <copy of the scenario dir with seeds 808-815>`. Admission is refused often under other agents' load; retried with backoff, never bypassed.
