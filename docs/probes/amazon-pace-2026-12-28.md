# Where the Amazon levelling time goes, G1 pin d07a200e9c, 2026-12-28

Card amapace (TASK-76061), AC 1. Read-only analysis of finished arm logs. Modelled on [g1-paladin-2026-12-27.md](g1-paladin-2026-12-27.md). Tags: V = read in the named field or line of `zstdcat out/*.bot.log.zst` under `~/.cache/andyrecert/<experiment>/level.fresh-andariel-<arm>-b-<seed>/` (the arm dirs below), S = secondary (area names from the D2 area-id list, `ARM.txt`), U = computed by me from V fields (a count, share or rate) or unverified. Every number is V unless marked U. Nothing was run in the game; no file in the arm dirs was changed.

## Setup

- Amazon arms: `exp-g1-amazon-2026-12-27`, row `level.fresh-andariel-amazon-b`, seeds 129378 to 129381, virtual cap 4000 min (V: `ARM.txt`, `results.json` `budget_min` 4000), pin `d07a200e9c`, knob `bot.deathPauseResumeMin=30`. All four ended RED at the cap: `boss_killed` "0 lines", `virtual_min` 4000 (V: `results.json`). Seeds 129378 and 129380 never fought Andariel (V: no `boss run` line with boss Andariel in the log, table below); 129379 and 129381 did and failed.
- Seeds 129382 and 129383 are not read: their dirs hold an uncompressed `.bot.log` and no `results.json`, so they had not finished (V: `ls`). The replacement dir `exp-g1-amazon-repl-2026-12-28` is not read.
- Green comparison arms, same pin and row family (`ARM.txt` of each experiment, S): Assassin `exp-g1-assassin-2026-12-28` seeds 129391 (GREEN, 355 vmin) and 129389 (GREEN, 1410 vmin); Sorceress `exp-g1-sorc-2026-12-27` seeds 129351 (GREEN, 683 vmin) and 129348 (GREEN, 1293 vmin). Their last `minute` line `age` reads 354, 1409, 682, 1292 (V).
- Unit: the `minute` line fields `area`, `clvl`, `xp`, `kills`, `deaths`, `age`, `potions`, `gold`, `ammo`, `step`, `state`, `rstate`, `weapon` (V: first line inspected). `age` is the game (virtual) minute and rises by 1 per line; "minutes in area" below counts `minute` lines by their `area` field (U). The log of 129381 has 3547 `minute` lines for 3999 vmin, so its shares cover 89 percent of the run (U).

## 1. Game minutes per area (top 6, share of `minute` lines)

Area ids named from the standard D2 list (S): 1 Rogue Encampment (town), 2 Blood Moor, 3 Cold Plains, 4 Stony Field, 6 Black Marsh, 9 Den of Evil, 36 and 37 Catacombs levels 3 and 4. Area 28 and area 10 are not named here (U).

| arm | seed | minute lines | top areas (id: lines, share) |
|---|---|---|---|
| Amazon RED | 129378 | 3867 | 1: 2723 (70%), 2: 939 (24%), 3: 96 (2%), 4: 31 (1%), 9: 30 (1%), 10: 29 (1%) |
| Amazon RED | 129379 | 3890 | 1: 2236 (57%), 2: 752 (19%), 4: 529 (14%), 3: 101 (3%), 9: 41 (1%), 28: 39 (1%) |
| Amazon RED | 129380 | 3880 | 1: 2724 (70%), 2: 867 (22%), 4: 102 (3%), 3: 67 (2%), 6: 32 (1%), 9: 27 (1%) |
| Amazon RED | 129381 | 3547 | 1: 2148 (61%), 2: 815 (23%), 4: 163 (5%), 6: 126 (4%), 3: 90 (3%), 5: 46 (1%) |
| Assassin GREEN | 129391 | 352 | 1: 61 (17%), 4: 40 (11%), 6: 36 (10%), 2: 24 (7%), 3: 24 (7%), 9: 24 (7%) |
| Assassin GREEN | 129389 | 1390 | 1: 407 (29%), 4: 219 (16%), 3: 142 (10%), 2: 116 (8%), 37: 99 (7%), 36: 92 (7%) |
| Sorceress GREEN | 129351 | 672 | 4: 139 (21%), 2: 100 (15%), 1: 90 (13%), 3: 65 (10%), 9: 45 (7%), 6: 41 (6%) |
| Sorceress GREEN | 129348 | 1267 | 1: 369 (29%), 4: 228 (18%), 9: 103 (8%), 2: 96 (8%), 6: 84 (7%), 3: 81 (6%) |

Reading: the Amazon spends 57 to 70 percent of its minutes in town (area 1) against 13 to 29 percent for the green arms, and 19 to 24 percent in Blood Moor (V: table).

## 2. clvl, kills and deaths at fixed vmin

Rows take the last `minute` line with `age` at or below the mark; "end" is the last line. Where an arm ended before the mark the row repeats its end (marked with an asterisk).

| arm | seed | 250 | 500 | 1000 | 2000 | end |
|---|---|---|---|---|---|---|
| Amazon | 129378 | 10 / 1758 / 0 | 10 / 1950 / 0 | 10 / 1950 / 0 | 10 / 1950 / 0 | 10 / 1950 / 0 (age 3999) |
| Amazon | 129379 | 7 / 736 / 0 | 7 / 736 / 0 | 11 / 2066 / 3 | 15 / 4685 / 8 | 15 / 4685 / 8 (age 3999) |
| Amazon | 129380 | 8 / 1153 / 0 | 11 / 2542 / 2 | 12 / 3143 / 3 | 12 / 3143 / 3 | 12 / 3143 / 3 (age 3999) |
| Amazon | 129381 | 11 / 1656 / 2 | 14 / 3600 / 5 | 16 / 5037 / 6 | 16 / 5037 / 6 | 16 / 5042 / 6 (age 3999) |
| Assassin | 129391 | 14 / 2880 / 1 | 15 / 3991 / 3 * | 15 / 3991 / 3 * | 15 / 3991 / 3 * | 15 / 3991 / 3 (age 354) |
| Assassin | 129389 | 11 / 1629 / 2 | 14 / 3418 / 6 | 18 / 9012 / 12 | 20 / 13271 / 19 * | 20 / 13271 / 19 (age 1409) |
| Sorceress | 129351 | 10 / 1827 / 4 | 14 / 3728 / 11 | 16 / 5038 / 20 * | 16 / 5038 / 20 * | 16 / 5038 / 20 (age 682) |
| Sorceress | 129348 | 12 / 2034 / 6 | 12 / 2519 / 7 | 17 / 6801 / 28 | 19 / 9311 / 30 * | 19 / 9311 / 30 (age 1292) |

Cells are clvl / kills / deaths (V: `minute` fields `clvl`, `kills`, `deaths`). Deaths agree with the count of `"msg":"character died"` lines on all eight arms (V; Amazon 0, 8, 3, 6).

Reading: arm 129381 is as fast as the green arms to vmin 500 (clvl 14, 3600 kills, against clvl 14 and 14 for Assassin 129389 and Sorceress 129351) and then goes flat. The other three Amazon arms stall earlier: 129378 stops gaining kills at vmin 282 (U: last `minute` line where `kills` rose) and 129379 stops at vmin 180 for about 600 vmin (clvl 7 at age 78, clvl 8 at age 734; V: `clvl first reached` rows in the logs). 129380 last gains kills at vmin 766 (U).

## 3. Kills per clvl and xp per game hour, first 1000 vmin

First `age` and `kills` at which `clvl` reached 10 and 15 (V: first `minute` line with that `clvl`):

| arm | seed | clvl 10 at age / kills | clvl 15 at age / kills | kills per clvl gained to 10 (U) |
|---|---|---|---|---|
| Amazon | 129378 | 232 / 1647 | never (stuck at 10) | 183 |
| Amazon | 129379 | 806 / 1419 | 1313 / 4129 | 158 |
| Amazon | 129380 | 330 / 1770 | never (12 at 705) | 197 |
| Amazon | 129381 | 169 / 1201 | 519 / 3707 | 133 |
| Assassin | 129391 | 106 / 1239 | 261 / 2994 | 138 |
| Assassin | 129389 | 115 / 1287 | 504 / 3475 | 143 |
| Sorceress | 129351 | 228 / 1628 | 585 / 4430 | 181 |
| Sorceress | 129348 | 178 / 1494 | 714 / 4194 | 166 |

Kills per clvl is the same band for all classes (133 to 197 to clvl 10; U), so the Amazon does not need more kills per level. The gap is kills per hour.

| arm | seed | window (vmin) | kills per game hour (U) | xp per game hour (U) | deaths per game hour (U) |
|---|---|---|---|---|---|
| Amazon | 129378 | 1000 | 117 | 3930 | 0.00 |
| Amazon | 129379 | 1000 | 124 | 5178 | 0.18 |
| Amazon | 129380 | 1000 | 189 | 5831 | 0.18 |
| Amazon | 129381 | 1000 | 302 | 13442 | 0.36 |
| Assassin | 129391 | 354 (whole run) | 676 | 37109 | 0.51 |
| Assassin | 129389 | 1000 | 541 | 25164 | 0.72 |
| Sorceress | 129351 | 682 (whole run) | 443 | 19679 | 1.76 |
| Sorceress | 129348 | 1000 | 408 | 17197 | 1.68 |

Source: last `minute` line at or below the window, `kills`, `xp` (cumulative) and `deaths`, divided by `age` / 60 (U). Over the whole run the Amazon deaths are 0.00, 0.12, 0.05 and 0.09 per game hour against 0.51, 0.81, 1.76 and 1.40 for the green arms (U): the Amazon is not dying more, it is idle.

## 4. Town trips and deaths

| arm | seed | `town entry` lines | per game hour (U) | deaths | deaths per game hour (U) | `failsafe: paused` lines |
|---|---|---|---|---|---|---|
| Amazon | 129378 | 654 | 9.8 | 0 | 0.00 | 44 |
| Amazon | 129379 | 698 | 10.5 | 8 | 0.12 | 47 |
| Amazon | 129380 | 689 | 10.3 | 3 | 0.05 | 44 |
| Amazon | 129381 | 629 | 9.4 | 6 | 0.09 | 42 |
| Assassin | 129391 | 135 | 22.9 | 3 | 0.51 | 0 |
| Assassin | 129389 | 503 | 21.4 | 19 | 0.81 | 0 |
| Sorceress | 129351 | 193 | 17.0 | 20 | 1.76 | 0 |
| Sorceress | 129348 | 387 | 18.0 | 30 | 1.40 | 0 |

Town trips per hour are lower for the Amazon over the whole run, but the Amazon shows a different pattern: state `waiting` / step `Paused` (the failsafe: "Failsafe: sweep Blood Moor (bot: no progress). Esc, town, re-entry and restart did not help; paused itself, retrying in 5m0s", V: `failsafe: paused` lines, the Blood Moor sweep text 151 of 177 times; the rest read sweep Stony Field or "no progress in state clearing for 72s") occupies 2163 to 2424 minute lines per arm (59 to 63 percent; U) against 0 for Assassin 129391 and 150 (11 percent) and 155 (12 percent) for the two longer green arms (V: `step` "Paused"). On 129378 the paused minutes are in town (2415 of 2424 carry `area` 1; V), the other arms not split (U).

## 5. Act gate and boss runs

First gate line is logged within the first minute of every arm, at clvl 1 (V: `act gate met over the margin wall: the boss may start`, "10 levels under the recommended 11 ... so the fight is allowed: risky"); the gate was never the wait. Gate-line counts, first-met kind and boss runs (`boss run` lines, `killed` field):

| arm | seed | `act gate` lines (met-over-margin / met / unmet) | boss runs by boss, killed false/true |
|---|---|---|---|
| Amazon | 129378 | 96 (58 / 18 / 19) | Blood Raven 3/0 |
| Amazon | 129379 | 238 (143 / 46 / 47) | Blood Raven 4/1, The Smith 6/0, Andariel 10/0 |
| Amazon | 129380 | 124 (46 / 38 / 39) | Blood Raven 4/1, The Smith 3/0 |
| Amazon | 129381 | 239 (147 / 45 / 46) | Blood Raven 5/1, The Smith 3/0, Andariel 9/0 |
| Assassin | 129391 | 141 (103 / 19 / 19) | Blood Raven 1/1, Smith 4/0, Countess 0/1, Andariel 9/1 |
| Assassin | 129389 | 463 (283 / 90 / 90) | Blood Raven 1/1, Smith 4/0, Countess 1/1, Andariel 67/1 |
| Sorceress | 129351 | 190 (133 / 28 / 29) | Blood Raven 2/1, Smith 4/0, Countess 4/1, Andariel 4/1 |
| Sorceress | 129348 | 357 (232 / 62 / 63) | Blood Raven 0/1, Smith 3/0, Countess 1/1, Andariel 5/1 |

Amazon boss runs fail with "boss: attack failed 5 times" and retreat decisions at `potions` 0 (V: `boss decision` lines on 129379 and 129381: "stage line 60% ... trip 1/5", `potions`:0, `heroLife` 44 to 58). No Amazon arm kills any boss past Blood Raven, and no `boss run` line for The Countess exists in the Amazon logs (V: table).

## 6. Amazon skill and build facts visible in the log

- Main attack: the log line `combat no bound attack skill, swinging the basic attack` appears 141878, 115656, 134754 and 102409 times on the four Amazon arms (V: `msg` count; the bare substring count is higher, 176125 to 245544, because the text also sits in other lines, so the `msg` count is the one to cite). The line carries `known` 2 or 4 and `keys` 0 on 129381 (V: 204 lines `known:2,keys:0`, 102205 lines `known:4,keys:0`). The green arms print the line 0 times (V). So the Amazon plays the whole run with no skill bound to a key and attacks with the basic attack (U: this is the cause of low damage; the log shows the fallback, not the damage).
- The planner shadow names a plan the bot does not execute: `planner shadow: ... class=amazon plan=Exploding Arrow/4 profile=Exploding Arrow agree=true best=Exploding Arrow ... arch=ranged_physical ... warnings=mana_starved` (V: 129379 line, 2678 times; 129378 reads `plan=Fire Arrow/7 profile=Magic Arrow agree=false`, 3637 times; 129380 `Exploding Arrow/1`; 129381 `Exploding Arrow/5`). The planner picks a skill and sizes the skill points, but no `keys` is bound (V: `keys:0`); whether the point spend and the key binding are two separate steps in code is not read (U).
- Weapon is `launcher` (a bow) on 3855 to 3865 of the minute lines in each of the four arms (V: `weapon` field), `ammo` field 0 on 93, 81, 86 and 81 percent of the minute lines (U: 3593 of 3867, 3137 of 3890, 3350 of 3880, 2865 of 3547). After vmin 600 the share is 100, 80, 95 and 97 percent (U: 3390 of 3390, 2697 of 3360, 3162 of 3324, 2862 of 2958).
- Money: `gold` below 50 on 95, 90, 94 and 86 percent of the minute lines, `potions` 0 on 94, 85, 91 and 83 percent (U; V fields `gold`, `potions`). `rstate` `paused` and `step` `Paused` appear on the same minute lines (V). `refusedBy` on the last 129381 line reads `step:too_weak:687`, `step:route_closed:217`, `step:needs_gold_farm:123`, `hold:not_ready:112` (V: last `minute` line), so the planner step list refuses the next steps while the character is broke and weak.
- `akara reward not paid` appears 3 times on 129381 (V: "no skill point after talking to Akara (quest not complete, or the dialog missed)"); count on the other arms not read (U).

## Conclusions

- The dominant sink is idle time in town after the supplies run out: 57 to 70 percent of Amazon minutes are spent in town (V: area 1 share) and 59 to 63 percent sit in the failsafe pause "bot: no progress" (V: step `Paused`), against 13 to 29 percent town and 0 to 12 percent paused for the green arms. Pauses start at vmin 180, 479, 609 and 772 (U: first `Paused` `age`). Candidate levers: the no-progress failsafe and its 5 minute retry, and what it takes to leave a broke state.
- The Amazon is out of arrows and money almost all the time: `ammo` 0 on 81 to 93 percent of minutes (U), `gold` below 50 on 86 to 95 percent (U), and `potions` 0 on 83 to 94 percent (U). Gold never recovers (max `gold` 800 to 3181, V; shop buys 251 to 983 lines, V). Candidate levers: ammo resupply and gold farm rules for a launcher class; the rule that returns it to town with no money.
- No attack skill is bound: `combat no bound attack skill, swinging the basic attack` runs about 100000 to 140000 times per arm with `keys` 0 (V), where the green arms never print it (V). The planner shadow names Exploding Arrow or Fire Arrow but nothing binds it (V). Candidate lever: skill binding for the Amazon (U that this alone explains the kill rate; it explains the line, not the damage).
- The kills-per-level cost is not the problem: 133 to 197 kills per clvl gained to clvl 10 for all classes (U), and Amazon 129381 matches the green arms to vmin 500 (clvl 14). The gap is kills per game hour in the first 1000 vmin: 117 to 302 for the Amazon against 408 to 676 for the green arms (U). Candidate levers are the ones above, not the boss logic.
- The gate is not a wait: the act gate is met at clvl 1 on every arm (V); Amazon deaths per hour (0.00 to 0.12) are below the green arms (0.51 to 1.76; U). Amazon boss runs that do happen (Andariel 10 and 9 runs) end in retreat with 0 potions (V), a downstream symptom of the broke state, not a time sink (U).

## Not done

- Seeds 129382, 129383 and the replacement arms 129418 and 129419 are not read (unfinished or out of scope).
- No game run; the damage and ammo-use claims are the log fields only. The `skill` or `cast` field of `combat fight start` was not found in the lines read (U), so per-skill cast counts are not available from `minute` lines.
