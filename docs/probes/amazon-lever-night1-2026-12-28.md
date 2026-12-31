# Amazon stall-exit lever, night 1, 2026-12-28

Card amalever1 (TASK-76072). Read-only analysis of finished lever arms; follows [amazon-pace-2026-12-28.md](amazon-pace-2026-12-28.md) and [g1-druid-2026-12-28.md](g1-druid-2026-12-28.md). Design note: the amastall card (TASK-76067). Treatment change: card amahold (TASK-76068).

Tags: V = measured, read from `zstdcat out/*.bot.log.zst` of each arm (`minute` lines, fields `age`, `clvl`, `kills`, `deaths`, `ammo`, `gold`) and re-run with one script on 2026-12-28; U = computed from V fields or unverified. Nothing was run in the game. These are lever arms, not G1 attempts: every arm hit the cap, none was judged, so all of them are Unverified-labelled (docs/process/run-labels.md) and carry no gate weight. They are evidence for a design choice only.

## Setup (V: `ARM.txt`, `MANIFEST`, `RUN.txt` of each experiment)

| | treatment | control |
|---|---|---|
| experiment | `lever-amazon-amahold-2026-12-28` | `lever-amazon-ammoctl-2026-12-28` |
| tree | pin `d07a200e9c` plus cherry-pick of `agent/amahold` `722a1349ee` (Amazon `ammoHoldBuys` 2: potion and scroll buys keep 162 gold while arrows are owed) | pin `d07a200e9c`, nothing else |
| seeds | 129432 to 129435 | 129436 to 129439 |

Both: row `level.fresh-andariel-amazon-b`, knobs `town.ammoFirst` (1) and `bot.deathPauseResumeMin` (30), cap 1000 vmin (`ANDY_CAP_VMIN`), same engine build. Every arm ended BLOCKED at the cap (rc 3, "run not judged"), which is expected for a lever arm. Seed 129439 is VOID (no measured event); its log is complete to the cap and is used here.

Pass rule (from the manifest claim): no stretch at 0 arrows under 81 gold longer than 60 vmin; kills/h above 300 over the first 1000 vmin; at least 3 of 4 arms green at 1000 vmin; deaths/h not above the green arms.

## Per-seed table (V unless marked)

clvl / kills / deaths at the last `minute` line at or below the mark. "0-arrow min" counts `minute` lines with `ammo` 0. "Stretch" is the longest run of consecutive `minute` lines with `ammo` 0 and `gold` below 81 (U). kills/h is kills at vmin 1000 over `minute` lines divided by 60 (U). "Flat" means the 250, 500 and 1000 rows are identical.

| arm | seed | 250 | 500 | 1000 | 0-arrow min | stretch | kills/h | green (U) |
|---|---|---|---|---|---|---|---|---|
| amahold | 129432 | 7 / 769 / 0 | flat | flat | 817 | 817 | 50 | no |
| amahold | 129433 | 11 / 1761 / 3 | 13 / 3391 / 6 | 13 / 3703 / 6 | 297 | 146 | 274 | no |
| amahold | 129434 | 11 / 1751 / 1 | 11 / 2094 / 1 | 11 / 2096 / 1 | 766 | 744 | 119 | no |
| amahold | 129435 | 10 / 1729 / 0 | 12 / 3294 / 5 | 15 / 6369 / 18 | 121 | 57 | 385 | yes |
| control | 129436 | 11 / 1760 / 6 | 14 / 3621 / 11 | 17 / 7239 / 18 | 56 | 41 | 434 | yes |
| control | 129437 | 9 / 1482 / 0 | flat | flat | 731 | 724 | 98 | no |
| control | 129438 | 9 / 1281 / 0 | flat | flat | 864 | 814 | 75 | no |
| control | 129439 (VOID) | 11 / 1574 / 1 | flat | flat | 819 | 818 | 93 | no |

Writes after start: not obtained. The arm dirs carry no run id for `d2cheat ledger --since-run` and the ledger is not on this box (`d2cheat ledger --since-run level.fresh-andariel-amazon-b-129432` answers "no run-start marker"), so the line is missing for all eight arms and none counts as earned either way.

"Green" here means passes the three per-arm conditions (stretch at most 60, kills/h above 300, still gaining at vmin 1000), my reading of the rule (U).

## Verdict against the pass rule

- Treatment amahold: 1 of 4 green (129435: stretch 57, 385 kills/h, clvl 15 with 18 deaths at vmin 1000). Fails the 3-of-4 rule.
- Control ammoFirst alone: 1 of 4 green (129436: stretch 41, 434 kills/h, clvl 17, 18 deaths). Fails the same rule.
- The two green arms die alike (18 deaths in 1000 vmin each), so the deaths/h condition does not separate the arms (V).
- Six of eight arms spent 297 to 864 minute lines at 0 arrows (stretches 146 to 818) and gained almost nothing after the first 250 vmin on four of them. The amahold change did not reduce that share: 3 of 4 treatment seeds sit at 0 arrows for 297 minutes or more against 3 of 4 control seeds (V).
- Measured result: no gain from amahold over plain `town.ammoFirst=1`. The sample is 4 seeds per arm, so a small effect cannot be excluded; a large one (the 3-of-4 the card needs) is not there (U).

Recommendation: lane-hero card 76068 (amahold) should not merge on this evidence.

## Not known

- Why seeds 129432, 129437 and 129438 stall flat at clvl 7 to 9 (kills frozen from vmin 250 on). The logs show a very high count of `no bound attack skill` messages (tens of thousands per arm, V), which fits an arrow-less Amazon with no usable attack, but whether that is the cause or a symptom of a town loop was not traced (U).
- Whether the 0-arrow stretches end by gold arriving, a death reset or never; I did not read the exit events.
- Whether the green arms are better seeds (they are the only ones with early deaths and levels 11 or more by vmin 250) or whether early deaths change the gold path; 8 seeds cannot tell.
- Writes after start (see above), so no arm here can be called earned.

## Reproduce

`python3 -I /tmp/claude-1000/lever_stats.py ~/.cache/andyrecert/exp-lever-amazon-{amahold,ammoctl}-2026-12-28/*/out/*.bot.log.zst` (a throwaway script; the logic is the definitions above).
