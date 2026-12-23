# slgear: fresh earned Paladin to Andariel, default build and equip (A) against SoloLeveling start table with gear score equip (B)

> status: PARTIAL (seeds 2600 to 2603 read, 2604 and 2605 relaunched on tip 9a9177103). Card slgear, TASK-6910. Tags: V measured in the runner result, U not read.

Arms: A = default Paladin table, default equip (`leveler.gearScore` 0). B = `trigger.build sololeveling_paladin_start` plus `leveler.gearScore 1`. Rows `level.fresh-andariel-a` and `-b` (tools/provingground/scenarios/levelfresh.json), fresh level 1 hero, no setup write, kit earned, stop 90 game seconds after the Andariel kill or at 4000 virtual minutes. Seeds 2600 to 2605 (data/seeds/heldout.d/slgear.json). Lab: m4 (Mac mini), one mirrored worktree per run. Source: runner result files and bot logs, kept under ~/.cache/slgear/evidence*/ (not in git). Run label: the runner tags every run internally EARNED with `writes after start: 0`; the displayed label per docs/process/run-labels.md is Earned for B and for A where the default scored comparison counts (U: the report that prints the display label was not run).

## Runs that count (a tip with the tapper and hand-in fixes of the time)
| seed | arm | tip | outcome | game min (virtual) | min to clvl 10 / 14 / 18 | clvl at the fight | worn at the end (base codes, body slots) | deaths | chicken exits | merc revives | writes after start |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 2600 | B | e1429e077 | KILL | 525 | 100 / 258 / 507 | 18 | buc hla lbt lgl mbl scp skp | 0 | 6 | 5 | 0 |
| 2601 | B | e1429e077 | KILL | 404 | 99 / 177 / 393 | 18 | hla lbt lgl scp skp sml | 0 | 3 | 2 | 0 |
| 2601 | B | c9795bf12 | KILL | 391 | 82 / 151 / 384 | 18 | buc hla lbt lgl mbl scp skp | 0 | 1 | 4 | 0 |
| 2601 | A | c9795bf12 | KILL | 489 | 121 / 268 / 477 | 18 | hla mgl pa1 scp skp vbl vbt | 0 | 12 | 6 | 0 |
| 2602 | B | c9795bf12 | KILL (job cancelled later by the coordinator, see below) | about 504 to 520 (U: the kill line is at 03:40:59 EST, the Andariel chunk started at game minute 504) | 101 / 245 / 504 | 18 | not read (U: the cancel left no result state) | not read | 8 | not read | 0 (U) |
| 2603 | A | c9795bf12 | KILL | 632 | 144 / 374 / 618 | 18 | hla lbt lrg mbl mgl scp skp | 0 | 9 | 10 | 0 |
| 2603 | B | c9795bf12 | KILL (result RED, see below) | 444 | 112 / 231 / 435 | 18 | hla lgl mbl pa1 scp skp vbt | 0 | 6 | 9 | 0 |
| 2600 | A | (verification job 20261207-015313-2a0483-9a53b8) | KILL | 568 | not read (U) | 18 | not read (U) | not read | not read | not read | 0 |

Game minutes at the kill: A 489 and 632 (and 568 for seed 2600 from the coordinator's job), B 391 to 525 (2602 B about 504 to 520, from the kill line time). Times to clvl 18: A 477 and 618, B 384, 393, 435, 507. Same-seed pairs on the same tip: 2601 (c9795bf12: A 489 against B 391) and 2603 (A 632 against B 444). This is one pair of seeds on one tip, a hint at an advantage for B at clvl 14 and 18 (151 against 268 and 231 against 374 to clvl 14), not a measured effect: n is 2 per arm, no interval is claimed, UNDECIDED. The `deaths` column is the bot's own counter from the last minute line (0 on every run above); chicken exits are the `Save and Exit requested (chicken` log lines, merc revives the `merc: revived` lines.

## Runs that do not count, with the reason
| seed | arm | tip | status | reason |
|---|---|---|---|---|
| 2600 | A | 4f0e7ea06 | VOID | cancelled in the first hour for the lab; no fight |
| 2601 | A | e1429e077 | VOID | pre-#2339 hand-in tapper bug: stalled at clvl 13 (route guard `clvl 13 < 14 (with merc)`), no Andariel chunk |
| 2602 | A | e1429e077 | VOID | same tapper stall (clvl 13), cancelled |
| 2601 | A | 887ef94d1 | VOID | stalled at clvl 13 at the 4000 minute cap: a second hand-in cause (heal held in town while a reward waits), fixed by #2346 |
| 2602 | B | 887ef94d1 | VOID | stalled at clvl 12 at the cap, same cause |
| 2602, 2603 | A and B | 887ef94d1 | VOID | stopped on that tip (no #2346) |
| 2602 | A | c9795bf12 | RED | not a kill: the Andariel chunk started at game minute 599 and the run reached the 4000 minute cap at clvl 23 with 44 chicken exits and 21 merc revives, 0 deaths; guard line at the end `blocked monastery (6 healing potions < 7)` |
| 2602 | B | c9795bf12 | counted as a KILL, status VOID | CORRECTION 2026-12-07: the bot log has `boss run Andariel killed:true loot:6` at 03:40:59 EST (taps log: state done at 03:41:00). The job kept running into Act 2 and the coordinator cancelled it at about game minute 1344 (labrun cancel, rc 143) to free the M4 slot, so there is no result state and the runner status reads VOID (collect.sh) |
| 2603 | B | c9795bf12 | RED in the result, KILL in play | the result carries `4 hits` of the potion-not-drunk invariant; the run did kill Andariel (the kill line is in the result) at 444 game minutes. The invariant false positive is fixed by #2359; counted here as a kill, flagged |
| 2604 | A | c9795bf12 | not representative | hit the pre-#2357 tapper give-up (stop 9 of 8) at clvl 23 |
| 2604 | B | c9795bf12 | cancelled | 15 minutes in, old tip, replaced by the pair below |

## Still to run
Seeds 2604 and 2605, A and B, on tip 9a9177103 (contains #2353, #2355 to #2359 and #2350, #2351), job ids in ~/.cache/slgear/jobs6.txt (U until read). Seed 2600 B and 2602 B were not rerun on a tip with #2346 and #2359; 2600 A is the verification job. At least 4 seeds per arm on a tip with both fixes are wanted before any statement beyond the hint above.

## What is solid
V: with the two tapper and hand-in fixes merged, arm A kills Andariel on the earned path (2601, 2603, 2600 verification); arm B does on every seed it ran that was not stalled by a harness bug (2600, 2601 twice, 2602, 2603: 5 kills in 5 runs), with 0 setup writes, 0 deaths on the counter, and a worn set that always holds helm, weapon hand items, gloves, belt and boots from play. U: any speed claim, and the 2602 A no-kill (clvl 23 at the 4000 minute cap, tapper give-up, fixed by #2355 and #2357, not rerun), and chickens per kill (the counts include town leaves).

Note 2026-12-23: the heavy evidence of the slgear arms (evidence, evidence3, r-0c750d, r-d7b582) and the earnedrun summaries were deleted by the owner to free disk; the small text files (detail, jobs, launch scripts, compare.py, notes) were kept.
