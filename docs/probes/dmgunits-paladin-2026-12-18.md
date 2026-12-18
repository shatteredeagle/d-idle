# dmgunits: six Paladin pairs (2026-12-18, card dmgresult)

> status: result record. Numbers are lane-lab's report (R) unless tagged V (read by the writer in the lab run dir `DMG/*/out/results.json` and `effcfg.json`). Verdict on the knob is the owner's; the knob `bot.monDmgPct` is not flipped.

## Setup
- Six Paladin pairs, seeds 3000-3005 (R). Treatment row `level.fresh-andariel-b-dmgfix` (knob `bot.monDmgPct` (1), set by the scenario row; `monDmgPct` is present in both effcfg files, V) against control `level.fresh-andariel-b` (knob default 0).
- Pin `0ecc4857b` (V: `bot_commit` in results.json), NIGHT_CFG `97739ada4ec3` (R). A private seeds copy served the single-run entry, because the drain accepts only the recert rows (R). Label from the repo register `data/seeds/heldout.d/dmgunits.json` (`seed_registered` true, R).
- All 12 runs ledger EARNED, `writes after start: 0`, Andariel killed (R).
- Status per run (V): control 6 of 6 GREEN; dmgfix 5 of 6 GREEN, seed 3005 RED ("invariant life-zero-alive: wanted 0 hits, got 1 hits").

## Per pair (control / dmgfix, R)
| seed | deaths | opened a town portal | game minutes to the kill |
|---|---|---|---|
| 3000 | 3 / 2 | 11 / 4 | 387 / 504 |
| 3001 | 2 / 4 | 9 / 4 | 494 / 493 |
| 3002 | 2 / 1 | 9 / 1 | 246 / 490 |
| 3003 | 2 / 2 | 2 / 0 | 416 / 527 |
| 3004 | 3 / 2 | 5 / 3 | 429 / 463 |
| 3005 | 3 / 4 | 4 / 9 | 445 / 410 |

Per pair deaths: dmgfix fewer in 3 (3000, 3002, 3004), equal in 1 (3003), more in 2 (3001, 3005). The dmgfix 3001 run needed 13 failed Andariel attempts before the kill (R).

## Sums (control vs dmgfix, R)
- Deaths 15 vs 15.
- Deaths with a cast-blocked skip in the 60 s before: 15 of 15 vs 14 of 15 (log heuristic, not proof).
- Opened a town portal 40 vs 21.
- "combat early portal skipped": 114 (cast-blocked 90, no-portal-scroll 13, not-in-fight 8, staged 2, earlier-rule 1) vs 80 (cast-blocked 64, no-portal-scroll 5, not-in-fight 6, staged 4, earlier-rule 1).
- Game minutes to the kill 2417 (mean 403) vs 2887 (mean 481).
- GREEN 6 of 6 vs 5 of 6.

## Reading for the enable criterion
Criterion in `data/darklaunch/bot.monDmgPct.json`: "no more deaths than the paired -b arm and no cast the guard would have blocked ending in a death".
- First half holds: 15 vs 15 deaths.
- Second half is NOT shown: every dmgfix death but one still follows a cast-blocked skip (14 of 15, heuristic).
- The damage-unit fix alone does not retune the guard: expected damage stays above life by a wide factor (`docs/research/monster-damage-units-2026-12-08.md`; castguard analysis in card TASK-75036).
- Fewer town portals and 20 percent more game time to the kill with dmgfix are not a gain on this n.
- n=6, Paladin only. The Sorceress half (seeds 3006-3011) is not run and needs the owner's long-run go.

## Open question for lane-bot
Seed 3005 dmgfix is RED by one life-zero-alive hit although the pin has the 20 s respawn grace. Why the grace did not cover that hit is not known (U).

## Reproduce
Run files: the lab run dir `DMG/` (per arm `level.fresh-andariel-b[-dmgfix]-<seed>/out/`); the pair table comes from the lab table script.
