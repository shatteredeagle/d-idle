# E9 Safety verdicts by emitter, and arbiter shadow agreement (round 2, items 5 and 6)

Read-only. Repo ~/code/d2lod-wt/coordinator at origin/main ffffda04ef. Tags: V = checked (file:line or command over the logs), S = read in a doc/comment, U = not checked or inferred. Virtual time (vt) is used for every window; the bot.log timestamps are wall time, so a log line without a vtMs got its vt by linear interpolation between the neighbouring `journal` lines (V, 130k to 157k journal lines per Sorceress arm; error is well under the 1 s windows; U for exact sub-100 ms ordering, where I used log-line order instead).

## 0. Logs used, and what was NOT possible
| arm | class | pin | virtual length | source (V) |
|---|---|---|---|---|
| RN6180 | Sorceress (Nova profile, castGuardMode=0) | 169d67da8 | 2503 vmin (~41.7 vh), 7697 fights | night-2026-12-18-L/RN6180/.../out/*.bot.log.zst |
| RN6181 | Sorceress (same arm family) | see ARM.txt | 2360 vmin (~39 vh), 7649 fights | RN6181 same path |
| P1 | Paladin, defaults, FINAL-MAIN profile | 644274844 | 460 vmin (~7.7 vh), 1578 fights | P1/level.fresh-andariel-b-recert-6166/out |

P1 is the only Paladin log in that folder, it is a short (~30 min wall) profiling arm whose results.json says BLOCKED (exit 143, stopped), so the Paladin column is small. The `.jnl.zst` files are the d2dctl command journal (verbs and hashes), not the decision journal; the decision journal is the `"msg":"journal"` lines inside bot.log (V). The "journal" mentioned in the brief therefore = those lines. Other Paladin arms (GH*, GP*, GQP* under night-2026-12-18) were not read (U).

## 1. Emitters (where each safety verdict is produced) V
| emitter | what it emits | file:line | log evidence used |
|---|---|---|---|
| Guard goroutine | polls `Fighter.Safety` every bot.watchMs 50; reflex drink without cancel; else cancel(safetyInterrupt) | internal/bot/loop.go:1230 (guardOnce), 1262-1284 (verdict, vetoes, reflexDrink, cancel) | `guard: reflex drank ...` internal/bot/safetylat.go:125 (reflexDrink starts :101) |
| Guard-cancel path in the Run goroutine | `handleSafety` then `carryOut`: portal / chicken / crowd-abandon, creates the emergency trip | internal/bot/loop.go:1048 (handleSafety), 1057-1073 (`guard: drank`, `crowd: walk abandoned`, `l.trip = ...`), 358-372 (carryOut, `safety decision`) | `safety decision action=...` loop.go:372; I count it as G (it is the guard's cancel being served) |
| Fight loop | survival is step 1 of every tick: calls `Fighter.Act` itself, returns ErrTownPortal / ErrChicken; also `abortFight` (resource.AbortFight), crowd retreat | internal/combat/fight.go:304-340 (survival, journal `preempted_by act=drink-life/town-portal/crowd-abandon/chicken`), 365-366 (abort_fight), safetyFor internal/combat/nest.go:52 | journal `ev=engage code=preempted_by act=...` |
| Boss runner | own ladder: stageRetreat (portal trip), escape, chicken, hold | internal/boss/run.go:131-140 (`boss decision` log), internal/boss/encounter.go:602 (stageRetreat), run.go:321/348/380/916/1228 (call sites) | `boss decision kind=retreat/escape/hold` |
| Executor (not an emitter) | `Fighter.Act` -> drinkMode logs `combat potion`; called by BOTH guard and fight loop | internal/combat/fighter.go:430 (Act), 507 (`f.info("potion"...)`) | used to count executed drinks |

Caveat (V): `safety decision` and `combat potion` do not say who asked. I attribute a `combat potion` to the guard when the next log line is `guard: reflex drank` within 10 ms wall (the reflex path logs it right after Act returns); all other life potions are "fight/other" (fight loop, or other callers). Attribution of potions is therefore good for the guard, loose for the rest (U).

## 2. Emissions per emitter (V, counts over the whole arm)
| action class | RN6180 F / G / B | RN6181 F / G / B | P1 (Pal) F / G / B |
|---|---|---|---|
| life/rejuv drink | 372 / 1047 / - | 356 / 1081 / - | 50 / 122 / - |
| mana drink | 779 / (not in guard path) / - | 767 / - / - | 11 / - / - |
| town portal | 38 / 153 / - | 48 / 119 / - | 3 / 12 / - |
| crowd abandon | 33 / 281 (+123 `crowd: walk abandoned`) / - | 21 / 143 (+87) / - | 0 / 16 (+2) / - |
| chicken | 5 / 39 / - | 2 / 45 / - | 0 / 0 / - |
| crowd retreat (step away) | 48 / 58 / - | 40 / 45 / - | 15 / 9 / - |
| abort_fight (AbortFight) | 92 / - / - | 130 / - / - | 0 |
| boss retreat / escape / hold | - / - / 12 / 2 / 17 | - / - / 32 / 1 / 2 | - |
| executed life potions (`combat potion` healing+rejuv) | 1200 | 1206 | 167 |

Reading (V): the guard side outnumbers the fight loop on every action it can take except retreat/abort; 1042 of 1200 (87%) of executed life potions in RN6180, 1076/1206 (89%) in RN6181, 122/167 (73%) in P1 were reflex drinks of the guard. Survival in practice is the guard's reflex path, not the fight loop's step 1. The G crowd-abandon count (281, 143) exceeds the number of distinct abandons because one verdict is logged by carryOut repeatedly: in the two episodes below the line `safety decision crowd-abandon` appears 3 to 4 times within 60 ms wall while the portal cast is refused (`portal cast refused: expected damage ...`) and the potion rule answers `not drinking because chose crowd-abandon first`.

## 3. Two emitters inside one virtual second (V)
Window: any two safety emissions from different emitters within 1.0 vt. (excludes mana, includes B.)
| | RN6180 | RN6181 | P1 (Paladin) |
|---|---|---|---|
| fights with a safety emission (of all fights) | 1418 / 7697 | 1439 / 7649 | 94 / 1578 |
| of those: emitters in the same fight window: F only / G only / F+G / with boss | 634 / 340 / 431 / 13 | 633 / 366 / 407 / 33 | 11 / 30 / 53 / 0 |
| share of safety-fights with 2+ emitters | 31% (440) | 30% (433) | 56% (53) |
| cross-emitter pairs <= 1 vt | 654 | 617 | 69 |
| same-emitter pairs <= 1 vt (for scale) | 945 | 758 | 84 |

Pair types (V), counts RN6180 / RN6181 / P1:
| pair | RN6180 | RN6181 | P1 |
|---|---|---|---|
| same class, both emitters (drink+drink) | 368 | 354 | 47 |
| same class (crowd-abandon+crowd-abandon) | 78 | 53 | 0 |
| same class (portal+portal / retreat+retreat / chicken) | 25 | 28 | 1 |
| DISAGREE: drink vs crowd-abandon | 74 | 43 | 1 |
| DISAGREE: drink vs town portal | 28 | 30 | 5 |
| DISAGREE: drink vs crowd retreat | 19 | 25 | 14 |
| DISAGREE: drink vs boss retreat or escape | 6 | 26 | 0 |
| DISAGREE: drink vs chicken | 3 | 1 | 0 |
| DISAGREE: leave vs leave of a different kind (portal/chicken/abandon/abort/retreat/boss) | ~20 | ~26 | 1 |
| drink / mana | 32 | 28 | 0 |

"Disagree" here means the two emitters asked for different things in the same vt second (one drinks, one leaves; or two different leave actions). It does not mean the final outcome was wrong: for drink vs leave the later action usually wins and the drink is the guard's reflex (it does not cancel). 151 (RN6180), 151 (RN6181), 21 (P1) pairs are that kind (sum of the DISAGREE rows; the leave-vs-leave row is approximate, +-3).

Leave-type verdict episodes (clusters of leave events within 3 vt): RN6180 253 (G only 146, F+G 79, F only 14, boss only 13, B+G 1); RN6181 227 (G 109, F+G 69, F 16, B 26, B+G 6, B+F+G 1); P1 15 (G 10, F+G 3, F 2). In 17 / 20 / 2 of them more than one distinct leave action appeared (portal + crowd-abandon, chicken + portal, boss retreat + chicken + portal ...).

### 3.1 Double drinks (V, by log order and the `combat potion` lines)
Executed life potions closer than 1.0 vt to the previous one: RN6180 156 of 1200 (13.0%), RN6181 166 of 1206 (13.8%), P1 22 of 167 (13.2%). Median gap 0.03 vt (RN6180), 0.10 (RN6181), 0.11 (P1). Under 0.1 vt: 94, 85, 10 (stale-read doubles; in 96 of 156, 89 of 166 and 10 of 22 pairs both potions logged the same life value, V). By attributed pair (guard=reflex line, else fight/other): RN6180 guard+guard 59, guard then other 82, other then guard 12, other+other 3; RN6181 83, 71, 10, 2; P1 10, 9, 2, 1. The potion gap (potionGapMs 1000, drinkTooSoon) did not stop these (V that they happened; why is U). The Paladin shows the same share, so this is not a Sorceress-only effect (P1 episode 3 below: healing and rejuvenation drunk 14 ms wall apart at life 60%).

## 4. Five episodes (V, from the raw logs; wall times; vt from the journal)
Episode A, RN6180, 13:48:04 (wall), area 4, 4 hostiles. Fight loop and guard on the same fight inside 0.15 vt.
- journal `preempted_by act=drink-life` (fight loop), then `combat potion col 2 life 51` and `guard: reflex drank healing at life 66%` in the same millisecond, a second `combat potion` + `guard: reflex drank` 76 ms later, still life 66% on the read.
- 10 ms later the fight loop picks crowd-abandon (`preempted_by act=crowd-abandon`, vt 6380.56, drink 6379.32 to 6380.4 earlier): `portal cast refused: expected damage 8940 over 6.0 s reaches 26 (50% of life 52), 4 adjacent`, and the potion rule says `not drinking because chose crowd-abandon first life=67% belt=hp=0`. The belt was empty (hp=0 after the two drinks).
- Then `safety decision crowd-abandon` x3 (guard path, 6 ms apart), `d2d town portal attempt failed`, `no town portal and no waypoint: walking the level chain to town`. Outcome: the hero reached town at 34/77 life; no death. Disagreement: the same fight, drink verdict (guard reflex) vs leave verdict (fight loop) vs a portal the castGuard refuses, with the potion rule deferring to the leave verdict that cannot execute.
Episode B, RN6180, 14:55:12, area 7, 7 hostiles. Same pattern: fight-loop drink-life, reflex drink in 3 ms, fight loop crowd-abandon 0.2 vt later, portal cast refused (`reaches 42 (50% of life 84)`), `not drinking because chose crowd-abandon first life=72% belt=hp=0`, `safety decision crowd-abandon` x4, `d2d town portal attempt failed`; the hero ended at 87/116 in town, survived. Four verdicts for one decision in 60 ms wall.
Episode C, RN6181, 14:51:36, area 10, 8 hostiles, life 24%. Three emitters in 1.7 vt: fight loop `drink-life` (vt 19280.76) then the fight loop `town-portal` (19280.76, `not drinking because chose town-portal first`), then the guard `reflex drank healing at life 24%` (col 3) 26 ms wall after the fight loop's own potion (col 1, same life 25), fight end `townPortal`, then the guard path `safety decision town-portal life=10` (a second portal request after the fight loop already ended on one). Outcome: arrived in town at 16/101. Two potions for one hit (same life reading 25), two portal requests.
Episode D, RN6181, 16:21:49, area 37 (Catacombs 4), Andariel stage, hero at 4%. Four emitters in about 4.5 vt: reflex drink at 4%; fight loop `town-portal` (`chose chicken first`, `d2d town portal attempt failed`); the boss runner `boss decision retreat reason 'stage line 60% (forced false), trip 1/3' heroLife 4` (decided at 4% when the line is 60%); the guard path `safety decision town-portal life 6`; then `early portal skipped action=chicken` and `safety decision chicken` and `relaunch reason chicken`. Boss run cancelled `the hero's own safety exit ended the run`. Outcome: left the game (chicken) at 4%, not dead; potions=0, belt hp=0. The stage retreat line (60%) was crossed long before the boss runner looked (the same kind as the 40% line crossed at 19% in RN6181 15:19:29, V, boss decision retreat heroLife 19).
Episode E, P1 (Paladin), 14:36:09, area 28, The Smith hazard:adds. Fight loop `crowd-retreat` (step away at 66%, vt 8398.00) then the guard `reflex drank healing at life 60%` (col 3, life read 135) and 14 ms wall later `reflex drank rejuvenation at life 60%` (col 2, read 134): two different potion types for one 60% reading, one guard reflex + the fight's retreat in the same second. No death. This is the Paladin showing the same overlap (retreat vs reflex drink 14 pairs, 20% of its cross-emitter pairs).
(An extra episode: RN6180 14:46:39, abort_fight at life 37% by the fight loop, `safety decision chicken` from the guard path 20 ms later at life 29%: the hero left the game with no potions. Two leave verdicts, different kinds.)

## 5. Arbiter shadow agreement (item 6)
How it is logged (V): `arbiter shadow` lines (internal/bot/shadow.go:185, arbiter_control.go:127) are written ONLY on divergence and are rate limited per (chain family, arbiter family) pair to one per bot.arbiterLogGapSec 60 vt (internal/arbiter/shadow.go:94; env/tuning_bot.go:222). The denominator is in the `minute` line attribute `arb=family=diverged/ticks`, summed over the run (Shadow.Drain, internal/arbiter/shadow.go:125). A "tick" is one chain decision where the chain family is known (internal/arbiter/shadow.go:75-85); it is a decision, not a second. `tick` lines (1/vt s, facts only, bot/ticklog.go:17) carry no arbiter answer, so a per-second agreement was not computed (the replay tool arbiter.Replay could, not run, U). Control is off (bot.arbiterControl 0, env/tuning_bot.go:222; V in the ARM knobs, none set it) so the chain decided every tick.
| family (chain's) | RN6180 ticks / diverged / agree | RN6181 | P1 (Paladin) |
|---|---|---|---|
| quest | 3040 / 3040 / 0% | 2728 / 2728 / 0% | 25 / 25 / 0% |
| level | 1466 / 819 / 44% | 1761 / 967 / 45% | 944 / 41 / 96% |
| chores | 1991 / 450 / 77% | 1696 / 410 / 76% | 117 / 36 / 69% |
| recovery | 1025 / 518 / 50% | 1145 / 526 / 54% | 0 |
| player | 2 / 2 / 0% | 2 / 2 / 0% | 0 |
| survive | 0 ticks | 0 ticks | 0 ticks |
| all | 7524 / 4829 / 36% | 7332 / 4633 / 37% | 1086 / 102 / 91% |
No arbiter panics (panics=0, V). `survive` never appears as the chain family in the ticks (the chain family map returns survive only for WhyGuardExit, bot/shadow.go:238), so the shadow carries no agreement number for the safety layer at all; the arbiter's `inDanger` fact is fed from the same `Fighter.Safety` the guard and fight loop call (bot/shadow.go inDanger), i.e. the arbiter has no safety verdict of its own (S, the code comment, review 11 N3).
Where they differ (V, 1589 / 1365 / 59 logged lines): chain -> arbiter pair counts, RN6180: quest>recovery 627, quest>resupply 226, level>recovery 217, chores>recovery 165, quest>level 132, recovery>resupply 112, chores>level 58, level>resupply 41; survive appears 2 and 6 times as the arbiter's choice (quest/chores > survive). Reasons: 611 of 627 quest>recovery lines say `refused: needs gold (wakes on: gold in purse or stash rises)` (the arbiter wants a gold farm while the chain runs the quest step); 205 quest>resupply say `class objective below upkeep`. In the Paladin arm almost all divergence is "nothing else wanted: level the hero" (46 of 59), a benign tie.
Which side the later outcome favoured: no counterfactual exists (control was off), so this is correlation over virtual minutes (V, minute-line deltas), with the caveat that a divergence line is only logged once per 60 vt per pair, so "no divergence line" does not mean agreement:
| minutes with a logged divergence | RN6180 deaths per vh / xp per vmin / gold per vmin | RN6181 |
|---|---|---|
| none logged (938 / 851 vmin) | 0.43 / 183 / +8.0 | 1.04 / 208 / +9.4 |
| quest>recovery (597 / 507) | 1.29 / 215 / -10.3 | 3.02 / 293 / -9.6 |
| level>recovery (206 / 139) | 1.33 / 147 / -6.7 | 1.35 / 131 / -7.7 |
| quest>resupply (209 / 198) | 1.40 / 104 / -2.9 | 1.77 / 121 / -5.7 |
| quest>level (120 / 125) | 0.49 / 359 / -6.5 | 0.0 / 127 / -9.9 |
Deaths: about 13 of 32 deaths (41%) in RN6180 and about 26 of 49 (53%) in RN6181 fell in the quest>recovery minutes, which are 24% and 22% of virtual time. The arbiter's "needs gold" preference tracks a state where the hero has no gold and the belt is empty (episodes A to D all show belt hp=0), and the deaths cluster there, but the chain was also acting in that state, so this supports "the shadow noticed poverty" and not "its choice would have been better" (U).

## Observations (max 10)
1. The guard, not the fight loop, carries the potion economy: 87-89% of executed life potions in the two Sorceress arms and 73% in the Paladin are guard reflex drinks (V). The fight loop's step-1 survival block is mostly a second asker.
2. About 30% of Sorceress safety-fights (56% of the Paladin's few) have both guard and fight loop verdicts in the same virtual second (V); the two consumers share one pure function but not one decision.
3. Doubles are not rare: 13% of life potions follow another within 1 vt in all three arms, and 8% (94 of 1200) within 0.1 vt on the same life reading (V). The potion gap did not prevent them.
4. A drink verdict and a leave verdict meet in one second about 150 times per Sorceress arm (151/151, V); in the sampled episodes the leave verdict cannot be carried out (portal refused by castGuard, belt empty, `chose crowd-abandon first` blocks the drink) and the same crowd-abandon is logged 3-4 times in 60 ms wall.
5. The boss runner's stage retreat acts late: heroLife 19 and 4 at stage lines 40 and 60 (V, two cases), after the guard has already emitted drinks and a portal; it then cancels the run as "the hero's own safety exit ended the run".
6. The arbiter shadow agrees with the chain on 36-37% of Sorceress decisions and 91% of the Paladin's (V); quest is 0% agreement in every arm because the arbiter never selects the quest source in these logs (the log reason: needs gold, refused).
7. The shadow has no number for the safety layer: `survive` never occurs as a chain family, and its danger fact is the same `Fighter.Safety` call (V, S).
8. Divergence minutes hold 41% and 53% of the deaths in 24% and 22% of the time (V, correlation only); the shadow flags a poverty state (needs gold, empty belt) but there is no control-on arm in these logs to tell whose choice was better (U).
9. The shadow's divergence log is rate limited to one line per 60 vt per pair, so any count from the log lines (1589, 1365, 59) understates the divergences; only the minute-line counters are complete (V).
10. Limits: one short Paladin arm; emitter attribution of drinks rests on log order and a 10 ms rule; vt for guard lines is interpolated; the replay tool for a per-second agreement was not run (U).
