# R1: honest state of the d2lod-bot Go codebase, and hypothesis verdicts

Round 1 of the architecture review (owner request 2026-12-20). Reviewer: Fable. Read-only; nothing committed, no game, no arms. Tree: `origin/main` at `ffffda04ef` (the evidence pack E1 to E6 was written at `dd520187b5`; counts I re-ran are on the newer tip). This file is the honest state and the verdicts. It is NOT a design.

Tags: V = I ran or read it myself in this round (command or file named). S = read in an evidence file or doc, not re-checked. U = not checked, or my judgment. Units: bot.log timestamps are wall time; `age`, `elapsed`, `sinceLastTripSec`, `vtMs` are virtual. Every per-hour figure below is per VIRTUAL hour ("vh"), computed from the `minute` line's `age` field.

## 0. Bottom line

1. The bloat is real, and it is of three kinds that must be kept apart: code breadth (one `*Runner` with 834 methods in 111 files; V), lever count (575 knobs, 342 forty days ago; V), and process volume (61 percent of all commits touch no code lane, 3,327 cards; S E1). None of the three is the main reason the Sorceress fails Andariel.
2. The main reason, on the saved logs of five arms that I parsed myself (section 1.7), is the hero's state when it arrives: a Sorceress with 115 to 138 life, 0 to 2 mana potions, a dead mercenary and a median purse of about 60 gold, after 11 to 19 game hours to reach level 16. The Paladin on the same code and the same rule stack arrives with 252 life and a median purse of 950 gold after 5.4 game hours, and wins at the first attempt with one death in the whole run. Same architecture, opposite outcome.
3. The Sorceress is not short of income (3.9k gold per game hour against the Paladin's 4.4k). She spends it: about half of every gold piece goes to town portal scrolls (14 to 20 per game hour against the Paladin's 5), and she backs off for lack of mana 107 to 130 times per game hour (Paladin 0). That is a supply policy problem made of our own rules and of numbers that differ from SoloLeveling. It is a rules problem, but in the supply and trip rules, not mainly in the cancel layers the evidence pack concentrated on.
4. Performance: the bot process is no longer the problem (0.2 to 0.25 cores per arm, S E5). The real performance problem today is game hours per verdict (a Sorceress arm needs 39 to 67 game hours, a Paladin arm 7) and host contention from agents and preflights. Structure is a minor term. Levers cost no measurable CPU.
5. The project cannot prove a behaviour-neutral refactor of the safety, trip or boss layers today, and cannot see a 10 point change in kill rate at any affordable sample. It CAN see the mechanism metrics of section 1.7 with 2 to 9 arms per side, because they differ by 3 to 15 times between a working and a failing hero and vary by about 25 percent inside a group. The project has been measuring the wrong end of the pipe.
6. Three earlier simplifications (intent arbiter 11-19, one town supply plan 11-20, one admission function 11-26) were each added beside the old mechanism and are still not the default (V, section 1.5). Net effect of every consolidation so far: one more layer. Any plan from round 2 has to explain why it would end differently.

I do not recommend a rewrite. Nothing in the evidence forces one, and the Paladin result argues against it.

## 1. The honest state

### 1.1 Size and shape

| Fact | Value | Tag |
|---|---|---|
| Non-test Go | about 390k to 410k lines, 234 packages (154 internal, 80 cmd) | S E1, E5 |
| Test Go | about 300k lines, about 9,000 test functions | S E1, E6 |
| `internal/bot` | 130 non-test files, 30,468 lines; 11,084 lines on 11-01 (2.75 times in 50 days) | V `wc`; growth S E1 |
| Methods on `*Runner` | 834 with receiver `r` in 111 files (E1 says 838) | V grep |
| Top four packages (bot, watch, cmd/d2bot, combat) | 99k lines, 25 percent of production Go | S E1 |
| `internal/` directories | 135 | V `ls` |
| Knobs in `docs/knobs.md` | 575; 342 on 11-10, 458 on 12-01 | V `git show` per date |
| Commits (non-merge) | 16,128 in 51 days; 61 percent touch no code lane | S E1 |
| Cards | 3,327; 752 in Verify before today's cleanup | S E1 |

Shape, in one paragraph. The decision core is a breadth monolith, not a set of giant functions: only 3 functions in `internal/bot` exceed 150 lines (S E1). Behaviour is the sum of many small hooks on one object with three mutable stores (Runner 147 fields with 33 atomics, loopState 125, observer 126; S E2) and two mutexes. Around it sit packages that were meant to become the single owner of one concern each (`arbiter`, `admit`, `danger`, `survival`, `supply`, `decide`, `power`, `readiness`, `resource`), most of them partly wired. The composition root `cmd/d2bot` holds 21k lines and imports 101 packages. The runtime brain imports the web view package `internal/watch` (S E1). There are no import cycles.

### 1.2 Where control lives

Control lives in three places that are not one model (S E2, spot-checked V in `internal/bot/loop.go:1230-1333`):

1. `step()` in `loop.go`: about 20 pre-action gates, first true wins.
2. `runGoal` in `goal.go`: a chain of about 40 hooks, first true wins. This is the planner.
3. `guardOnce` in `loop.go`: the guard, which looks at the world after every game step and may cancel the running action. I read it: 13 cancel sites in a fixed order (game event, menu, fight stall, death, pause, safety, chores outside town, field crowd, drought, re-plan, player, checkpoint, points, trip due, stuck). The guard is the real scheduler; the goal chain only proposes.

Under these, the fighter has its own loop with its own survival step, the boss runner has a second complete survival ladder with its own life lines, and navigation has its own yield and stuck rules. The arbiter that ADR 0020 chose to replace the goal chain runs as a shadow (knob `bot.arbiterControl` default 0; V `internal/env/tuning_bot.go:463`).

### 1.3 How many ways a hero action can be cancelled or rewritten

| Count | What | Tag |
|---|---|---|
| 13 | cancel sites in one guard look, strict order | V |
| 19 | cancel categories handled in one switch in `do()` | S E2 |
| at least 14 | rewrite or veto points between the first life-percent read and the key press for one safety verdict | S E2 |
| 2 | independent consumers of the same safety function (guard and fight loop), de-duplicated by timers | S E2, code comment |
| 25 or more | distinct life-percent lines owned by 6 layers in the 10 to 90 band | S E2 |
| 15 | sites that create a town trip, fed by 12 or more trip producers | S E2 |
| 8 to 9 | area-entry judges, plus about 14 picker filters | S E2 |
| about 13 | sources of a level floor for a quest or area | S E2 |
| about 13 | kinds of pause | S E2 |
| 6 | answers to "is a portal available", two of them made to differ on purpose | S E2 |

Comparison point (V, read in `~/d2d-lab/priorart/SoloLeveling`): SoloLeveling's whole hero survival is one block of about 80 lines in `ToolsThread.js:690-763` with four hero lines (drink below 75, rejuvenate below 50, leave the game at 10, town at 35 through the 129-line `TownChicken.js`). It also has two consumers by thread (the tools thread drinks while the main thread attacks), so a second thread is not the difference. The difference is one owner per decision: the attack code never drinks, and nothing rewrites the tools thread's verdict.

### 1.4 Levers

- 575 registered knobs in 18 groups; 96 default to 0; 202 cannot be moved by a handicap profile, so about 373 are also moved by 5 handicap profiles; 7 precedence layers (S E3).
- The real lever count is higher than 575. Thresholds also live in data tables (`admission.json`, `actgates.json`, `encounters.json` with 5 Andariel rows, `scriptlines.json`, `profiles.json`, `classtraits.json`, mode files) and in literals (S E2, E3). Nobody has a total.
- Evidence per knob, by E3's generous grep heuristic: 128 with any measurement cue, 42 with a SoloLeveling basis, 22 tagged guesses, 7 dead, 376 with nothing. `docs/knobs.md` still says no knob has a recorded live A/B of its range (S).
- "Default" means three different things: code defaults, the app preset, and the arm baseline. I confirmed the last one (V `RN6180/ARM.txt`): every Nova arm runs `bot.castGuardMode=0, route.brokeWaiveMin=30, bot.deathPauseResumeMin=30, quests.autoRetryNoCap=1`. Three of those four differ from the shipped default. No recent arm measures what ships, and a measured run also takes other code paths than the app (`D2BOT_RUN`, 32 reads in 24 files; S project review Q2-1).
- A lever shows its coupling in its own description. `combat.drinkLifePct` is 55; the description (V `internal/env/tuning_combat.go:151`) records that SoloLeveling uses 75 and that raising ours above the kite line 60, the crowd drink line 65 and the danger drink line 60 "makes the hero drink instead of fighting". So an alignment the owner's rule asks for is blocked by three other invented lines. That is the lever problem in one row.

### 1.5 How the system has been changing

- Growth: `internal/bot` 2.75 times in 50 days, combat 2 times, knobs plus 233 in 40 days (V, S).
- Churn is concentrated: `goal.go` 149 commits, `runner.go` 122, `loop.go` 97, `fighter.go` 98; about 70 percent of bot fix commits land in five files; 25 to 33 hand-resolved merges per hot file (S E1). A fix is small (median 2 files). The pain is frequency in the same place.
- Failure classes (S E4, 23 rows): ordering, deadlock or priority 7; invented gate without measurement 6; estimator disagreement 4; with co-causes, duplicated source of truth appears in 9 of 23. Median lag from introduction to detection 37 days. Twelve of 23 were found by reading, 7 by an earned run, 3 by log replay. Fixes are almost all "merged, not verified live".
- Unfinished consolidations (V, first commit dates from `git log --reverse` and the dark-launch rows):

| Consolidation | Decided or started | State today |
|---|---|---|
| Intent arbiter replaces the goal chain (ADR 0020) | `internal/arbiter` first commit 11-19; row dark since 11-26 | default 0, shadow runs every tick, review date 12-17 passed |
| One supply need drives town (ADR 0028, `town.plan`) | row dark since 11-20 | default 0 = "old town code" |
| One admission function (`internal/admit`) | first commit 11-26 | older judges still run in front of it (S E2) |
| Danger score (`internal/danger`, `combat.dangerScore`) | 11-14, row 12-05 | off, "by design" |
| Cast guard replacement (`bot.castGuardMode` 2 and 3) | 12-18 | default 0 is the estimator its own file says over-predicts about 600 times (S E2) |
| Banded tuning in combat | present | no non-test caller (S E2) |

Each of these was the simplification. Each stopped at "runs beside the old one". I think the cause is the same every time (U, but it fits H5): there was no instrument that could say the new mechanism is equal or better, so the switch was never thrown, and the old mechanism kept receiving fixes.

- Process: the dark-launch cap of 5 is met by moving rows to "by design" (22 rows, 5 created 12-18 and 12-19; S E3). 263 Done cards changed play code with a result of "not verified live" (S project review Q1-4). On 12-20 a preflight took 100 to 290 s and failed its 300 s budget under load 60 to 88 from 15 parallel workers (S handoff 18:54).

### 1.6 What has gone well and must be kept

1. The Paladin passes Act 1 earned: seed 6140 GREEN with zero writes, and the three other arm F Paladins also GREEN (S project review Q1-6; 6140 re-parsed by me, section 1.7). This is the existence proof that the current code can play.
2. SoloLeveling alignment works when applied: the first Paladin kill came on the aligned pin; the Nova band (a data alignment, not a new rule) moved the Sorceress from 0 kills in 227 Andariel runs to 2 arms with a kill of 7 started (S handoff).
3. Lockstep and determinism: about 15 times time compression; six full-bot runs byte-identical for about 383k journal records, red only at the final tick (S E6). Few bot projects have this. It is the base of any safe change.
4. Honesty machinery: the earned label computed by the runner, the writes ledger, V/S/U tags, the unit correction made in the open within the hour on 12-20 (S handoff 18:15). The culture catches its own errors; the tools do not yet prevent them.
5. Data-driven builds: skill ids are data (2 numeric literals, both in the skill table; S E1). Seven classes exist as tables.
6. The journal and `d2why`: decisions, refusals, holds and attempts with virtual time and reason codes. My whole section 1.7 was possible in under an hour because these lines exist.
7. CPU work of 12-18: d2bot from 1.1 to 1.6 cores down to 0.2 to 0.28 with no decision changed (S E5).
8. Lanes and the merge queue keep main green with about 60 merges a day and no import cycles.

### 1.7 New measurement in this round: the hero at the door (V)

Method: `zstdcat <arm>.bot.log.zst | python3 -I sum.py` over five saved earned logs; all rates divide by the last `minute` line's `age` (virtual minutes). The script is saved as `~/.cache/tick/archreview/sum.py`; the inputs are under `~/.cache/andyrecert/night-2026-12-18{,-L}/`. Five arms, one seed each, so this is a strong pattern, not a distribution.

| | Paladin F 6140 (GREEN) | Sorc RN6180 (kill at attempt 19) | Sorc RN6181 (kill at 59) | Sorc RN6179 (no kill) | Sorc RK6172C control (no kill) |
|---|---|---|---|---|---|
| Game hours in the log | 6.9 | 41.7 | 39.4 | 66.7 | 66.7 |
| Game hours to level 16 | 5.4 | 12.5 | 11.3 | 18.8 | 14.2 |
| Level at the end | 17 | 19 | 19 | 20 | 19 |
| Max life at the end | 252 | 138 | 138 | 149 | 138 |
| Deaths (per vh) | 1 (0.14) | 32 (0.77) | 49 (1.25) | 67 (1.01) | 77 (1.16) |
| Purse, median / 90th percentile | 950 / 3,130 | 56 / 470 | 62 / 580 | 61 / 845 | 87 / 994 |
| Sold to vendors per vh | 4.4k | 3.9k | 3.8k | 3.5k | 3.5k |
| Spent in shops per vh | 0.7k | 3.8k | 3.4k | 3.1k | 2.8k |
| Portal scrolls bought (per vh) | 34 (4.9) | 829 (19.9) | 737 (18.7) | 1,147 (17.2) | 955 (14.3) |
| Scroll share of shop spend | 56 percent of a small total | 52 percent | 50 percent | 50 percent | 45 percent |
| Healing / mana potions bought | 44 / 0 | 921 / 737 | 921 / 637 | 1,307 / 1,103 | 1,726 / 882 |
| Town entries per vh | 8.4 | 21.2 | 19.8 | 19.0 | 14.7 |
| "out of mana: backing off" per vh | 0 | 185 | 130 | 117 | 107 |
| Andariel runs / kills | 1 / 1 | 22 / 1 | 59 / 1 | 42 / 0 | 94 / 0 |
| Top trip reason | merc revive | low on mana potions | low on mana potions | low on mana potions | low on mana potions |

What the table says:

1. The two classes earn the same. The Sorceress spends about five times more per hour and ends every hour broke. Half of her spending is portal scrolls. One scroll costs 100 gold; she buys about two potions per shop visit (RN6180: 1,658 potions in 809 shop visits), so the trip's overhead exceeds its payload.
2. Trips fire on the cooldown edge. In RN6180 the `town trip` lines for "low on mana potions" carry `sinceLastTripSec` of 240, 240, 241, 242, 243 with gold 59 to 80: the only brake on the trip is a 240 s timer, and the hero cannot afford what the trip is for. One mana potion costs 60 gold there (44,220 gold for 737).
3. Mana is the binding resource. A back-off for lack of mana happens in roughly every fight (7,699 back-offs against 7,698 fight starts in RN6180). SoloLeveling's Sorceress carries two belt columns of mana of four (`Config.BeltColumn = ["hp","mp","mp","rv"]`, V) and drinks at 65 percent; ours shows 0 to 2 mana potions in the belt at almost every safety line.
4. At Andariel the failing attempts end in 25 to 120 virtual seconds with the boss at 96 to 100 percent in 10 of 16 attempts with a view (RN6180, S lab table, consistent with my read of the phase lines: `attack` and `hazard:adds` alternate, hero life 100 to 70 in two wall seconds, `bossHit=False`). The kill attempt took 42 virtual seconds and one healing potion. So the fight is short and winnable when the hero starts it supplied, and lost before it starts otherwise.
5. Time: after level 16 the Sorceress spends 25 to 50 game hours in a loop of attempt, death, farm. That loop, not CPU, is why an arm takes 3 to 4 wall hours.
6. The control arm (pre-Nova) and the Nova arms have the same economy. The Nova band changed damage, and kills appeared; it did not change the spiral.

Limits: one Paladin seed parsed (three more GREEN exist, not parsed). I did not separate gold lost on death from the purse figures. `level 16` is a convenience mark, not a gate. Whether Akara's stock forces Minor potions at level 19 (the belt shows Minor Healing throughout) is U; the handoff says a card `potiontier` was closed, I did not read it.

### 1.8 What the evidence does not show

- No measurement of SoloLeveling itself in our lab. "SoloLeveling does it with fewer rules" is a code reading (V) plus community reputation (U), not an earned run. SoloLeveling is also not small: 49k lines on top of about 97k lines of kolbot, and kolbot's `Config.js` has about 538 keyed lines (V `wc`, grep). It is simpler in the decision path, not in total size.
- No profile of d2d, which costs twice the bot (S E5).
- No count of how often each cancel cause, gate or knob branch actually fires across arms. E2 built its map from code. I counted one arm's journal: 7,355 `hold:not_ready`, 506 `needs_gold_farm`, 63 `route_closed` in RN6180 (V), which says the quest board's readiness hold is the most frequent refusal by two orders of magnitude, and nobody has asked whether it is right.
- No arm on the shipped default configuration.
- Nothing about the other five classes beyond tables. The Sorceress pattern (plan and profile disagree) is expected to repeat for Barbarian and Necromancer (S E4), U.
- E6's power arithmetic uses kill rate and deaths per arm. It is correct for those metrics and too pessimistic for the project, see H5.
- Corrections to the pack: E2's "about 379 registered knobs" is a grep undercount (575 is right, V). E5's "the old 2.7 per arm figure is in no file" stands. E1's 838 methods is 834 by my grep, same finding.

## 2. Hypothesis verdicts

Confidence is my own: high = I would be surprised to be wrong; medium = the evidence points one way but one probe could turn it; low = a reasoned guess.

### H1: behaviour problems are mostly caused by interacting invented rules, not by missing capabilities or game difficulty

Verdict: PARTLY TRUE, and aimed at the wrong layer. Confidence medium.

- Not game difficulty (high confidence). The Paladin wins at the first attempt. The Sorceress wins in 42 virtual seconds when she arrives supplied. The game is beatable at these levels.
- Missing or misaligned capability is a real share (medium). The largest single gain so far was a data alignment: Nova instead of Charged Bolt, 0 kills in 227 runs to kills in 2 of 7 arms (S). The mercenary is dead in most Sorceress fights (V, `merc: seen ... alive=false` 584 lines in RN6180). Shrines never fired, the belt swap never worked (S E4). These are not rule interactions.
- Interacting invented rules are the largest share, but in supply, not in cancellation (medium). The cancel at Andariel is mostly correct behaviour: lane-bot's own analysis has the hero at a median 9 percent life with an empty belt in 8 of 13 "safety town-portal" cancels (S handoff 18:18), and SoloLeveling would also leave at 35 and quit at 10. Blaming the cancel layers for those attempts is blaming the fire alarm. What put the hero there is section 1.7: trip triggers per commodity, a 240 s cooldown as the only brake, about two potions per 100-gold trip, a mana policy that backs off instead of drinking, a life-drink line at 55 where SoloLeveling uses 75, and poverty rules that react to the purse those trips emptied.
- The pure rule-interaction failures in E4 are real and separate: the scroll-versus-potions shop deadlock (run void, 73 deaths), the 129-minute crowd stall behind a portal guard that over-predicts by about 600 times, the waiver flapping. They produce stalls and void runs. They do not explain the kill rate.

Separation asked for in the brief ("hero at 10 percent with an empty belt against a boss at 100 percent: rules or damage?"): mostly supply (rules and numbers of ours), partly build data (Nova, merc), not raw damage. The kill attempts show the damage is enough when it is applied.

Falsifier: give a Sorceress arm SoloLeveling's supply policy through existing knobs and data only (belt two mana columns, drink life 75, drink mana 65, fill the belt on every visit, trip only on SoloLeveling's conditions) and nothing else. If scrolls per game hour, purse and out-of-mana back-offs do not move toward the Paladin's, or they move and the kill rate does not, H1 as restated is wrong and the problem is combat execution. Cheapest measurement: 3 arms per side, read at level 16 (about 1 wall hour each), mechanism metrics only.

### H2: the structure is a significant cause of the performance problem

Verdict: FALSE as stated; TRUE for one mechanism that is now mostly paid down. Confidence high on the first half, medium on the size.

Define the problem first. There are four candidates, and they differ by orders of magnitude:

| Candidate | Size today | Structural? |
|---|---|---|
| Game hours per verdict | Sorceress 39 to 67 game hours per arm against Paladin 7 (V): a factor of 6 to 10 | No. It is play quality. |
| Host contention | load 22 to 88 on 16 cores from agents, preflights and other sessions; preflight over its 300 s budget (S) | No. It is how many things run at once. |
| Per-step cost of an arm | d2bot 0.19 to 0.25 cores, d2d 0.35 to 0.46 (S E5); snapshot-read verbs 1,884 s of about 7,800 wall s, about 24 percent of wall | Partly: 1.4 full reads per step, one reader per consumer |
| Gate time | hygiene 190 s, two checks are 100 s of it; `internal/bot` tests 290 s of a 5m45 run (S E5) | Slightly: one 30k-line package is one test binary |

The old CPU problem (1.1 to 1.6 cores) was allocation per consumer read plus garbage collection, and yes, the shape "every consumer builds its own view of the world" caused it. Twelve local fixes removed about 80 percent without touching a decision. What is left of it is bounded: if one shared snapshot per step replaced 1.4 reads, the gain is at most about a quarter of the read share, a few percent of wall time (U arithmetic from E5). Levers, watchdogs and invariants cost under 1.5 percent of a core (S). 834 methods on one type cost nothing at run time.

So: a refactor will not buy speed. Better play buys a factor of 6 on the Sorceress arm. Fewer parallel agents on the worker host buys the preflight back.

Falsifier: a d2d profile showing that the bot's 17 verbs per step drive most of d2d's 0.4 core. Then the read pattern is worth up to a third of arm CPU and the structural share goes up. Cheapest measurement: `perf top` or a sampling profile of one d2d process for 60 s on a running arm (read-only).

### H3: we have too many levers

Verdict: TRUE, with a precise meaning. Confidence high.

- It is not a CPU cost (S E5) and most levers are not individually harmful.
- The count exceeds the project's capacity to evidence them by two orders of magnitude. An earned A/B on kill rate needs about 92 arms per side for a 20 point effect (S E6). Even on the cheaper mechanism metrics a clean comparison is about 3 to 9 arms per side. The lab runs about 6 arms at once. That is a budget of a few lever decisions per week against 575 knobs plus the table rows. Most levers will never have evidence. That is arithmetic, not a judgment of anyone's work.
- Levers are being used as the unit of caution. A fix ships as a new default-0 knob because nobody can prove it safe; the arm baseline then turns it on; the shipped default stays off. The result is three configurations and no measured one (section 1.4).
- Levers multiply through coupling: the `drinkLifePct` row; five places for the Andariel start level; 25 life lines.
- Load-bearing set (U, from which numbers appear in the arm logs and the SoloLeveling files): the four hero survival lines, the belt layout and potion floors, the trip triggers and cooldown, the chicken line, the build and skill band tables, the mercenary policy, the area sequence conditions. On the order of 30 to 50 numbers. SoloLeveling's class file sets about that many play-relevant values per class.
- Is it "the cost of experimentation"? Partly: 26 dark rows are experiments. But 376 knobs with no record and 96 default-0 switches are not an experiment log; an experiment has a result.

Falsifier: a census showing that most knobs change observable behaviour in a typical run and that the changes matter. Cheapest measurement: build the arm binary with `go build -cover`, run one Sorceress and one Paladin arm, and read block coverage of `internal/{bot,combat,town,resource,boss,admit}`. Every knob-guarded branch that never executes in an earned Act 1 run is a lever with no bearing on the gate. I expect well under half to execute (U).

### H4: a simpler architecture would play better

Verdict: UNPROVEN as stated. A simpler POLICY would very likely play better for the Sorceress; whether a simpler ARCHITECTURE is needed to get there is open. Confidence low to medium.

- For: SoloLeveling's decision path is linear and single-owner (V): a script walks, calls `Attack.kill("Andariel")`, and only the tools thread and the town thread may interrupt, on four numbers. Area gating is one line each ("Tristram while level under 15", "Countess when low on gold"); there is no level floor for Andariel at all (V `Globals.js:256`), no cast guard, no crowd abandon, no readiness margin, no trip-worth test. Our equivalent decisions pass through the counts of section 1.3.
- Against: the Paladin is green on our architecture. And every simplification tried so far added a layer (section 1.5). Architecture change has a poor record here; data alignment has a good one.
- What ours does that SoloLeveling cannot: it runs on our own engine at about 15 times real time, deterministically, with an earned label and a writes ledger; seven classes as data; softcore and hardcore from one system; a product layer (orders, quest start taps, vault, explanations of why) and the rule that the hero never asks and never waits; no code injection into a game process. Those requirements are why a guard and a board exist at all. They do not justify 14 rewrite points on one verdict.

Falsifier for "policy is enough": the H1 arm. If SoloLeveling's numbers cannot even be expressed through our knobs without the other lines fighting them (the `drinkLifePct` note predicts exactly that), then the architecture is in the way and H4 becomes true in its strong form. That is the single most informative experiment available, and trying to configure it is informative before a single arm runs.

### H5: the project can be changed safely at all

Verdict: YES for pure layers today; NOT YET for safety, trips, boss and the guard; and "safe" needs two different instruments. Confidence high.

- Equivalence (did a refactor change nothing): the instrument exists (`d2ddet` on the lockstep journal; six identical runs of about 383k records, S E6) but covers level 1 to 4, one seed, no deaths, no boss, is red at the final tick, and is not a gate. Unit tests pin single decisions; `internal/bot` has no golden of a decision sequence. So a refactor of the guard would merge on unit tests alone.
- Improvement (did a change make play better): E6 is right that kill rate cannot show 10 points. But section 1.7 gives metrics that differ by 3 to 15 times between a good and a bad hero and are tight inside a group: game minutes to level 16 across the four Sorceress arms 749, 676, 1,128, 853 (coefficient of variation about 23 percent); scrolls per game hour 14 to 20; purse median 56 to 87; back-offs 107 to 185. For a 30 percent shift at that spread about 9 arms per side are enough, for a factor of two 2 to 3 (V arithmetic, same formula as E6), and they can be read after about one wall hour instead of four.
- Process safety is strong (lanes, ownership, queue). It pins who may change a file, not what the hero does.

Falsifier: the mechanism metrics turn out not to predict Andariel kills (for example arms with a Paladin-like purse that still fail). Cheapest measurement: run my `sum.py` over all saved arm logs (about 90 exist) and correlate each metric with attempts-to-kill; no new run needed.

### H6 (mine): the dominant failure is an unowned hero-state economy, and the rule growth is its symptom

Verdict: SUPPORTED by five arms. Confidence medium.

No component owns the question "is this hero supplied and strong enough, and what is the cheapest way to make it so". Supply is decided by 12 trip producers, shop order flags, kit gates, poverty and recovery modes, waivers and boss restock hooks. Each was added after a specific death or stall. Together they hold the Sorceress in a stable bad equilibrium: frequent small trips, scrolls as the largest expense, no mana, deaths, poverty rules. The project measured the end of the pipe (kills, with huge variance) and patched the last visible symptom (the cancel, the guard, the waiver). Falsifier and measurement: same as H1.

### H7 (mine): the lever and layer growth is caused by missing cheap measurement, and process volume is the larger bloat

Verdict: SUPPORTED, partly by inference. Confidence medium.

Chain: no cheap behavioural test, so a fix cannot be proven, so it ships guarded and dark (a lever), so consolidations cannot be switched on (section 1.5), so layers accumulate, so the next failure is an interaction, found a median 37 days late by reading. Around it, verification moved into cards and documents: 61 percent of commits touch no code lane, 2,365 cards own docs, 263 play-code cards are Done and unverified (S). If this is right, deleting levers without first building the measurement will not hold; they will grow back. Falsifier: a period in the history where knobs fell or a shadow mechanism became default without new measurement; cheapest check is `git log` on `docs/knobs.md` row count by week and on default flips in `data/darklaunch/`.

### Verdict table

| | Hypothesis | Verdict | Confidence |
|---|---|---|---|
| H1 | failures are mostly interacting invented rules | partly: yes in supply and trips, no for the Andariel cancels; build data also matters | medium |
| H2 | structure is a significant cause of the performance problem | no; the performance problem is game hours per verdict and host contention | high / medium |
| H3 | too many levers | yes: far beyond evidence capacity; about 30 to 50 are load-bearing | high |
| H4 | a simpler architecture would play better | unproven; simpler policy very likely, architecture open | low to medium |
| H5 | the project can be changed safely | pure layers yes; guard, safety, trips, boss not yet; improvement is measurable with mechanism metrics | high |
| H6 | unowned hero-state economy is the dominant failure | supported on five arms | medium |
| H7 | missing cheap measurement drives lever and layer growth | supported, partly inferred | medium |

## 3. Cruxes

1. Is the Sorceress failure policy or execution? Now: section 1.7 says policy and supply. Missing: a run with SoloLeveling's supply numbers. Cheap: first try to write that configuration from existing knobs and tables (a desk exercise, one day, tells us whether the levers even allow it), then 3 arms per side read at level 16.
2. One owner for survival, or the guard and the fight loop both? Now: two consumers of one function de-duplicated by timers, plus the boss runner's own ladder; the doubles were real but small after the unit correction (S). SoloLeveling has two threads and one owner. Missing: how often the two consumers disagree or double-act in a run. Cheap: count from saved journals the safety verdicts by emitter per fight (read-only).
3. Layered vetoes or a single arbiter? Now: the arbiter exists, shadows every tick and has a golden replay; it never took control in 25 days. Missing: its agreement rate with the chain on recent arms and the reasons it was not switched on. Cheap: read `arbiter shadow` lines in saved logs (1,589 in RN6180, V) and the card history. If the answer is "nobody could prove it", that is H7.
4. Delete levers with no SoloLeveling basis and no measured effect, or freeze only? Now: 376 without evidence; arms already disable floors through overrides. Missing: which knob branches execute at all. Cheap: the coverage arm of H3. Deleting unexecuted branches is risk-free for Act 1 and tells us the true size of the live rule set.
5. What is the unit of evidence? Now: Andariel kills per arm, unpowered. Proposed: a fixed panel of mechanism metrics per class per level band, computed in virtual time by one tool. Missing: proof that the panel predicts kills. Cheap: `sum.py` over the roughly 90 saved logs.
6. Which configuration is "the bot"? Now: code default, app preset and arm baseline differ, and a measured run takes other code paths. Missing: one arm on the app configuration (the project review's card `apparm`). Until this is settled a refactor has no defined behaviour to preserve.
7. Can equivalence be extended past level 4? Now: `d2ddet` is identical for 383k records, red at the last tick, one seed. Missing: a deterministic start state at level 16 to 18 with a boss, deaths and trips. Cheap in agent time, needs a night window: fix the run-end race, then a pair on a saved earned hero. Without it, no change to the guard or safety layer can be proven neutral.
8. Does the Paladin stay green if the Sorceress fixes are made? The Paladin is the only regression reference the project has. Every direction below has to carry a Paladin arm as control.

## 4. Candidate directions (not a design)

A. Supply first, by data. Align the Sorceress supply and survival numbers and policies to SoloLeveling through existing tables and knobs; give the hero-state question one owner only where the levers refuse to express it. Changes: belt layout, potion lines, trip conditions, fill per visit, mercenary revival priority; removes or neutralises the rules that fight them. Risk: the levers cannot express it and it turns into B; Paladin regression. Needs first: crux 1 desk exercise, crux 5 panel. Size: small to medium (days to two weeks). Rests on H1, H6.

B. One owner per decision, staged. For each of survival, trip, admission and "is the hero ready": make the already-built single owner (arbiter family, supply plan, admit rows) the only path and delete the old one, one concern at a time, each stage gated by the panel and a determinism pair. Changes: the counts in section 1.3 fall; `goal.go` and `loop.go` shrink. Risk: this is the fourth attempt at what stalled three times; it fails the same way without crux 5 and 7 in place. Needs first: the measurement, a decision on crux 6. Size: large (several weeks). Rests on H4 (strong form), H7.

C. Measurement first, then prune. Build the metric panel and extend the determinism pair; run the coverage census; delete every knob and branch that does not execute in an earned Act 1 run of either class and has no product owner; freeze new levers except with a panel reading. No behaviour change intended. Risk: it improves nothing the player sees by itself; pruning unexecuted code can remove Act 2 or other-class paths that are frozen but wanted. Needs first: owner agreement that Act 1 on two classes defines "live". Size: medium. Rests on H3, H5, H7.

D. A SoloLeveling-shaped play core beside the product shell. Keep the engine, lockstep, journal, board and product layer; replace the play loop for field, town and boss with linear scripts and one survival owner, class by class behind a switch. Changes: most of `internal/bot` decision code for play. Risk: highest; it is a partial rewrite, loses 50 days of fixes whose reasons are only in code comments, and repeats the "beside the old one" pattern at the largest scale. Needs first: direction A to fail for a structural reason. Size: very large. Rests on H4 in its strong form, which is unproven.

E. Do nothing structural; keep fixing by card. Named for completeness. It is what produced the Paladin pass, and it is also what produced sections 1.3 to 1.5.

My current lean, to be tested in round 2 and not a recommendation yet: C and A together first (they share the measurement and are cheap), B only for the concerns where A shows the levers cannot express the SoloLeveling policy, D not at all unless A fails structurally.

## 5. Evidence wanted for round 2

All read-only unless marked; none needs me to run a game.

1. Mechanism panel over all saved logs: run the `sum.py` logic (virtual time) over every earned log under `~/.cache/andyrecert/` (about 90), both classes; table per arm; correlation of each metric with attempts-to-kill and with the kill flag. Tests H5, H6. Half a day, Sonnet.
2. The three other GREEN Paladin logs (6120, 6141, 6142) through the same script, to turn my one Paladin column into four.
3. Trip anatomy on two Sorceress arms: per trip, the reason, gold before, items bought, gold after, virtual seconds away, and whether the hero used a scroll both ways. Tests the "overhead exceeds payload" claim directly.
4. Where the scrolls go: 18 to 20 scrolls per game hour against 6 to 8 logged trips. Count portal casts by cause (trip, safety portal, crowd abandon, checkpoint, boss stage) from the journal.
5. Safety verdicts by emitter (guard against fight loop against boss runner) per fight, and how often two act inside one virtual second. Tests crux 2.
6. Arbiter shadow agreement with the goal chain on the same logs, by family. Tests crux 3.
7. A SoloLeveling supply sheet: for the Sorceress and the Paladin, each SoloLeveling value (belt columns, minimum columns, drink lines, town line, chicken, buffers, low-gold rule, area sequence conditions) next to ours, with the knob or table that holds it and a note where ours cannot express it. Desk work from `~/d2d-lab/priorart/SoloLeveling` and our tables. Tests H4.
8. A d2d sampling profile, 60 s, on one running arm. Tests H2's falsifier.
9. Needs one arm each, lab lane, when load allows: a coverage-instrumented binary (`go build -cover`, `GOCOVERDIR`) for one Sorceress and one Paladin arm to level 16. Tests H3 and sizes direction C. If the instrumented binary changes timing under lockstep, say so; the coverage is still valid.
10. Knob count per week and default flips per week from `git log` (tests H7's falsifier). An hour, Haiku.
11. Two questions for the owner, not urgent: is Act 1 on two classes the definition of "live code" for pruning purposes; and is the app configuration or the measured-run configuration the behaviour a refactor must preserve.

## 6. Method and limits of this round

- Read in full: MANDATE, E1 to E6, the 12-20c handoff, AGENTS.md, the "Current truth" block, the project review of 12-18. Read in part: SoloLeveling (`andariel.js`, `Globals.js` sequence checks, `ToolsThread.js` survival block, `TownChicken.js`, `Sorceress.SoloLeveling.js` config), `loop.go` guard, tuning files.
- Not read in full, relied on through the evidence files: the safety replay, the Sorceress deaths probe, the Act 2 comparison, the determinism review, the ADR texts, the priorart notes. If round 2 rests on any of them I will read it then.
- Ran myself: the counts in section 1.1, the knob history, the dark-launch rows, first-commit dates, and the five-arm log analysis. No helper agents were used.
- Weakest points of this file: section 1.7 is five arms and one Paladin; the load-bearing lever estimate and the read-cost ceiling are arithmetic, not measurement; H7 is an inference about cause.
