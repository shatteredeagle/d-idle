# andystage no-regression check, 2026-12-05 (card TASK-2200)

> status: PARTIAL. Paladin new and old arms ran; the Paladin A/A and all Sorceress arms are queued behind a full Mac lab (launcher in the lab dir, see HANDOFF there). Every cell is a CHEATED/IMPOSSIBLE setup (clvl and kit are SETUP writes, `writes after start: 0` by the runner's no_writes assert): mechanics only, direction not balance. Tags: V = read from the runner report.

Claim: the new staging (pull hold 3 s radius 30 before the pull, merc potion line 75, away-cell density) does not drop kills of 8 beyond A/A noise at the gate cell. Registered before any run: `data/seeds/heldout.d/andystage.json` (24 fresh seeds per class: new 3200-3207 / 3300-3307, old 3210-3217 / 3310-3317, A/A 3220-3227 / 3320-3327).

Cell: Paladin clvl 18, T18 kit, from town (the board's Start tap, crowd at the door), merc on, retreat on, Normal, 20 virtual minutes, `d2scenario bossarena plan -class Paladin -axis level -values 18 -gear T18 -merc on -retreat on -from-town -budget 20 -seeds ...`, Mac lab M4, judge: the runner. New arm = branch tip before the merge of main (0d7abede9), old arm = origin/main e6f6a3cd0.

| class | arm | seeds | kills of 8 | 95% interval | deaths | median kill s | merc alive | trips per cell |
|---|---|---|---|---|---|---|---|---|
| Paladin | new | 3200-3207 | 8 | 63 to 100 | 0 | 152 | 6 of 8 | 0.8 |
| Paladin | old | 3210-3217 | 7 | 47 to 100 | 0 | 209 | 5 of 8 | 1.6 |
| Paladin | A/A (old) | 3220-3227 | pending | | | | | |
| Sorceress | new | 3300-3307 | 7 (1 void: seed 3300 RED, no boss decision) | 59 to 100 of 7 | 0 | 46 | 6 of 7 | 0.0 |
| Sorceress | old, A/A | 3310-3327 | pending (launcher queued) | | | | | |

Reading (I): Paladin new is not below old (8 against 7, one seed; the old miss, seed 3214, ended "other", not a death). Zero deaths in 16 cells, so there is no death to explain with d2why. No A/A yet, so the difference of one kill is not yet separable from noise; the median kill time is lower (152 against 209 s) and the Paladin used fewer retreat trips. The Sorceress cell and the A/A decide whether the hold stays ON for the Sorceress row; if the new arm drops beyond the A/A gap, the hold ships dark: set `boss.pullHold` default 0 and add `data/darklaunch/boss.pullHold.json` (review_by within 3 days).
