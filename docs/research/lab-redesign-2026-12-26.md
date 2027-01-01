# Lab redesign: where the lab's time goes and how to get answers per hour (2026-12-26)

> status: research and proposal, 2026-12-26 (card labdesign, TASK-75893; owner request of the same day: "put more thoughts into how to make the lab better"). Docs only: no game was run, no arm started, no existing file changed; stored logs, the merge queue records and git history were only read. Nothing here is decided: section D is a proposal and section F holds the owner's questions. Builds on, and in places contradicts, [test-scope-plan-2026-12-25.md](test-scope-plan-2026-12-25.md) and the process review R1 of 2026-12-21 (in the coordinator's cache, not in this repo).
>
> Author line: agent run labdesign (Fable), branch agent/labdesign.

Tags: **V** = measured or read by me this session (source named), **S** = derived from V numbers or read in a named doc and not recomputed, **U** = estimate or not verified. Host names are roles: the worker host (16 cores, runs the arms), the builder container, the Windows PC lab, the lab Mac, the cloud build box.

Scope of the measurements (V): the three stored nights `~/.cache/andyrecert/night-2026-12-24-AD`, `night-2026-12-24-AF` and `night-2026-12-26-RN1`, read between 09:00 and 09:30 EST on 2026-12-26: 65 run folders, 284.2 arm wall-hours. Six RN1 arms were running when their logs were read and are counted as running; two of them ended before the last look (section G). Every log was streamed one arm at a time at nice 19. Queue numbers: `~/.cache/d2-mergeq/queue.jsonl`, `events.jsonl`, `worker.log` and `attempts/`, window 2026-12-23 08:58 to 2026-12-26 09:00 EST. My scripts and extracted rows are outside the repo in `~/.cache/labdesign-2026-12-26/` (section G).

## 0. Answers in short

1. **The arm verdict is the wrong unit of evidence (V).** The 65 arms contain 2,276 Andariel boss runs. 73 percent end as a retreat or a run cancelled from outside, 19 percent carry the bot's class `void/harness`, 1.6 percent kill. The Barbarian logged 5 kills in 1,240 runs. "RED at the cap" with 1 to 3 arms per cell is a lottery over 10 to 200 low-probability attempts. The sample the lab says it lacks is already in its logs, and the panel tool already counts it per arm; nobody pools it or decides on it.
2. **Only 19.5 percent of the arm-hours ended in a GREEN verdict; 65 percent of the non-GREEN hours came after the arm's last milestone (V).** "Dead" arms (no experience to the end) are 9 percent, not the bulk. A stall stop on played minutes removes them with no false stop on the stored data; the same rule on the virtual clock ("no gain for 300 virtual minutes") would have stopped 6 arms that later got the kill, because the clock fast-forwards through waits.
3. **Mechanism evidence is cheap and saturates early (V).** 90 percent of the assert passes of night AF were first satisfied by virtual minute 571 and 99 percent by 1,015; the arms ran to 4,000 and 6,000. A pilot with a must-fail control (12 runs) took 2 min 33 s of wall time.
4. **The lab's inputs go through main and its host is shared (V).** 20 merges of the recipe effort landed between the plan and the launch of the first recipe night. The queue was unusable for code and data branches for 4.0 of the 7.6 hours before the launch (red main 2 h 05, a broken gate wrapper 1 h 55). 18 of 30 failed queue attempts in three days were not the branch's fault. Since 2026-12-21 the merge gate runs on the arm host; an arm at host load 40 to 60 advances at 0.45 of its idle pace.
5. **Known fixes were not operational, and the lab did not see its own regression (V, the last part S).** The stop-at-the-read recommendation of 2026-12-21 stayed advisory; RN1's recipe said cap 4,500 and read at 600, the arms ran to 6,000. Two Amazon controls repeated the deadlock seen the night before. The wrapper deletes every arm's Earned milestone saves at the end of the run. Barbarian arms that got the Andariel kill: 5 of 6 on the pin of 12-24, 1 of 4 on the pin of 12-25, 0 of 6 on the pin of 12-26 (0 kills in 564 boss runs), 88 merges apart, and no line of the lab or coordinator handoffs flags it (V grep).

**Stage 0 (tonight, section D.1):** promote the Barbarian door saves before the wrapper deletes them (copies are safe); start no fresh long arm for a class with an open loop or no kill on the current pin, run first-fight door benches and S1 pilots instead; give every arm a runner-enforced cap (1,200 virtual minutes for exercise arms); register next week's seed pool in one merge; freeze launch inputs by 21:00 and deploy no gate change on a launch evening; send the attempt table to the hero and bot lanes.

## A. Measured diagnosis

### A.1 Where 284 arm-hours went (V)

Method: per arm, the `minute` lines of the bot log give wall time, age, clvl, experience, kills, area and step; the `split capture` lines of `run.log` give the milestone minutes (den, blood_raven, cain, countess, before_andariel, andariel, act2_entry); the ledger line gives verdict, label, pace and load. "At the boss door" = after the `before_andariel` split with no kill. "After the Act 2 entry" = time after the `andariel` or `act2_entry` split of a non-GREEN arm; nearly all of it is arms on pins before card act2r1enter, whose row still asked for the Radament kill.

| Class | Arms | Wall h | To a GREEN verdict | Play before the boss door (non-GREEN) | At the boss door, no kill | After the Act 2 entry, row wanted more | Dead: no experience to the end | Still running |
|---|---|---|---|---|---|---|---|---|
| All | 65 | 284.2 | 55.5 h (19.5 %) | 56.8 h (20.0 %) | 59.0 h (20.8 %) | 63.4 h (22.3 %) | 26.3 h (9.2 %) | 23.3 h (8.2 %) |
| Paladin | 8 | 3.7 | 86 % | 4 % | 0 | 10 % | 0 | 0 |
| Necromancer | 9 | 30.5 | 85 % | 10 % | 5 % | 0 | 0 | 0 |
| Sorceress | 22 | 82.7 | 29 % | 16 % | 29 % | 21 % | 0 | 5 % |
| Barbarian | 16 | 116.9 | 0 | 28 % | 28 % | 27 % | 0 | 16 % |
| Amazon | 7 | 30.5 | 8 % | 15 % | 3 % | 0 | 75 % | 0 |
| Druid, Assassin | 3 | 19.9 | 0 | 11 % | 0 | 70 % | 18 % | 0 |

- Verdicts (V): GREEN 26 arms, 55.5 h; RED 28 arms, 153.6 h; VOID 5 arms, 51.8 h; running 6 arms, 23.3 h at the read.
- Time after the last progress, 33 finished non-GREEN arms (V): after the last clvl gain 52,291 of 165,651 virtual minutes (32 percent) and 50.9 of 205.4 wall hours (25 percent); after the last milestone split 110,441 virtual minutes (67 percent) and 134.6 wall hours (65 percent). Amazon alone: 82 percent after the last clvl gain.
- Time to a GREEN verdict (V): Paladin 0.2 to 0.8 h (7 arms), Sorceress 0.9 to 4.8 h (10, median 2.1), Necromancer 0.2 to 6.6 h (8), Amazon 2.4 h (1). The Barbarian took 41 percent of all arm-hours and produced no GREEN arm.
- The dead shape (V): `night-2026-12-26-RN1/SXRA6815`, last experience gain at age 123, then 5,876 of 5,999 virtual minutes and 3.2 of 3.3 wall hours with the `minute` line reading `weapon launcher`, `ammo 0`, `gold 18`, step `Paused`. Six arms have this shape (Amazon 6685, 6718, 6719, 6815, 6816; Druid 6733): 26.3 wall hours after the last experience gain.
- The common shape is not dead (V): Barbarian arms reach the door at clvl 18 between minute 1,312 and 2,998, then fight, die, restock and retry to the cap. `SXRB6805`: door at 1,689, no kill by 5,999, 17 deaths, clvl 20.
- Cost is wall time, not virtual time (V): a waiting hero fast-forwards the clock. `night-2026-12-24-AF/SXBT6714` jumps from age 84 to 640 in 270 wall seconds, and RN1's `SXRS6810` from 841 to 1,354 in 271. A budget or a stop rule counted in virtual minutes measures the wrong thing.
- Cells (V, `ARM.txt` and ledgers of every night since 12-23): 72 (night, cell, pin) cells; 34 hold 1 arm, 17 hold 2, 18 hold 3, 2 hold 4, 1 holds 5. None reaches the 8 per side that R3 section 6.1 asks for a 30 percent shift (S). Night AF used seven pins (V `ARM.txt`).
- All stored nights (V, ledger `wall_s`): since 12-18, 907 arm-hours: GREEN 187.0 (21 percent), RED 386.4, VOID 334.0. Since 12-23, 461.1 arm-hours: GREEN 27 percent, RED 52 percent, VOID 21 percent.

### A.2 The attempt is the unit the logs already hold (V)

Every `boss run` line of the 65 bot logs, boss Andariel (script `boss3.py`, section G):

| Class | Arms | Andariel boss runs | Arms that got the kill | Runs per kill | Runs ended retreat or cancelled (`behaviour/misfire/retreat`) | Class `void/harness` |
|---|---|---|---|---|---|---|
| Paladin | 8 | 47 | 8 | 6 | 18 | 20 |
| Necromancer | 9 | 115 | 9 | 13 | 63 | 35 |
| Druid | 2 | 28 | 2 | 14 | 14 | 8 |
| Assassin | 1 | 23 | 1 | 23 | 6 | 2 |
| Amazon | 7 | 55 | 1 | 55 | 35 | 16 |
| Sorceress | 22 | 768 | 13 | 59 | 461 | 213 |
| Barbarian | 16 | 1,240 | 6 | 207 | 1,067 | 149 |
| All | 65 | 2,276 | 40 | 57 | 1,664 (73 %) | 443 (19 %) |

- Most runs do reach the boss (V, 7 arms sampled): `bossMaxLife` above 0 in 146 of 179 runs of `SXRS6809`, 132 of 148 of `SXBT6715`, 107 of 117 of `SXNN6114`. The usual error text is `context canceled` (158 of 179 in `SXRS6809`): the run is ended from outside the fight.
- A run is short (V, same arms; the line's `elapsed` field, which clock it uses is U): median 31 to 89 seconds; all Andariel runs of one arm add up to 16 to 225 minutes, 1.5 to 4 percent of the arm's virtual time.
- So an arm is 10 to 200 Bernoulli trials at a kill probability of 0.4 percent (Barbarian) to 17 percent (Paladin), reported as one bit. The fresh arms bought an attempt for 7.5 arm-minutes on average (284 h over 2,276 runs; Barbarian 5.7, Sorceress 6.5), and a Barbarian arm reaches the door only after 1.3 to 3.7 wall hours of Act 1 replay.
- The dominant end cause was already named for the Sorceress on 2026-12-20 ("run cancelled from outside by a town trip", S coordinator log of that day). Six days later it is 73 percent of all attempts and 86 percent of the Barbarian's. What ends the 443 `void/harness` runs is U: a question for the lab and bot lanes.
- `rowmetrics.py --panel` already counts boss runs, kills and stage retreats per arm (V `tools/provingground/rowmetrics.py`, `boss_metrics`), and the night table prints "boss runs" as one row among thirty (V `~/.cache/tick/signals-night-table.txt`). Nothing pools the runs by class, pin and knob, puts an interval on the rate, or decides on it.

### A.3 A regression the per-arm verdicts hid (V counts, S conclusion)

Barbarian, row `act2v.barbarian.r1.fresh`, Andariel kill inside the 6,000-minute budget (V: `andariel` split in `run.log`, and the first `minute` line in an Act 2 area):

| Pin (commit time) | Cells | Arms that got the kill | Andariel boss runs | Kills logged |
|---|---|---|---|---|
| 2483a2dbbf (12-24 15:33) | BC control 3 of 3, BT treatment 2 of 3 | 5 of 6 | 423 | 4 |
| 8deaa178cf (12-25 16:04) | BG0 0 of 2, BG1 1 of 2 | 1 of 4 | 253 | 1 |
| b207e5da90 (12-26 01:56) | RB control 0 of 3, RS treatment 0 of 3 | 0 of 6 (two still running at 5,400+ with no kill) | 564 | 0 |

At the first pin's rate of one kill per 85 runs, 564 runs would give about 6.6 kills; zero has a chance near 0.1 percent (S, Poisson). Fisher's test on kills in runs, the five kills of the first pin against none on the last, gives about 0.014 (S); both overstate it, because attempts cluster within a hero, and the seeds differ. 52 merges lie between the first two pins and 36 between the last two (V `git log --first-parent`). This is a probable regression, not a proven one. The point for the lab: the handoffs report "Barbarian RED at the cap" night after night, and I found no line that compares a control with the previous night's control (V grep of the lab and coordinator handoffs, not a full read). With 57 to 163 merges a day on main in the last five days (V queue records) and one control group per class per night at best, a per-arm verdict cannot localize a change.

### A.4 What the cheap instruments delivered (V)

- **Assert evaluator on stored arms.** Night AF, `~/.cache/tick/evaluate-AF-full.txt`: 27 cards, 17 PASS, 1 FAIL, 9 NOT-EXERCISED; two card batches closed Verify cards on evaluator passes, the second one 11 cards (cards evalclose and evalclose2, S coordinator log). Of the 268 PASS lines, the first virtual minute that satisfied the assert has median 65, p90 571, p99 1,015, maximum 1,986. An arm capped at 1,200 virtual minutes would have kept 98.9 percent of those passes.
- **S1 pilot with a must-fail control.** `pilot.barb-gohome.*`, budget 5 virtual minutes: 12 runs between 22:42:04 and 22:44:37 on 12-25, 17 to 30 s each (V `provingground-out/20261225-224204/ledger.jsonl` in the lab lead's worktree). The first batch came out wrong (treatment RED 6 of 6: the assert format had no explicit zero minimum), a fix merged at 22:59, and the rerun at 23:08 gave 6 of 6 GREEN in 80 s. Label Unverified by construction (CHEATED setup). The same question as an arm pair in RN1: six Barbarian arms of 4.8 to 7.0 wall hours each, no kill on either side, no reading.
- **Reading the engine source.** The decomp lane's six oracle reads closed none of the 24 Verify cards they were aimed at, and produced three bot findings instead (S coordinator log 12-26 02:25: `Runs()` true for all 557 monster rows and wrong for 465; 18 one-or-two-handed weapon rows skipped for the Barbarian; the belt strip click).
- **Milestone saves, produced and thrown away.** Every arm captures EARNED snapshots at each split (V `run.log`). `andyrecert.sh` points the snapshot root into the run folder (line 171) and removes it when the run ends (line 194). Snapshot folders survive in 4 of 41 run folders of night AF and 0 of 19 of night 12-23-R (V `ls`); the hero corpus holds 14 sets, Paladin and Sorceress only (V `ls` of the corpus). Segment rows for the other classes wait on saves the lab has already made dozens of times.

### A.5 Stop rules tested on the stored arms (V, simulation over the minute rows)

| Rule | Fires on | Of those, arms that later got the kill | Wall hours saved on the true stops |
|---|---|---|---|
| No clvl and no experience gain for 300 **virtual** minutes, after minute 120 | 28 arms | 6 (21 %) | not usable; with 600 minutes it fires on 13 and 3 later kill |
| No experience gain over 300 consecutive **minute lines** (played minutes), after 120 lines | 7 arms | 0 | 25.5 h (9.0 %) |
| Same, 120 lines | 7 | 0 | 27.6 h (9.7 %) |
| Same, 900 lines | 7 | 0 | 20.5 h (7.2 %) |
| Door budget: stop 1,500 virtual minutes after `before_andariel` without a kill | 22 | 5 | 29.2 h |
| Same, 2,600 virtual minutes | 12 | 0 | 12.2 h (4.3 %) |
| Stop at the goal (Act 2 entry) | 9 | 0 | 50.8 h; already in the rows since card act2r1enter |

- The seven arms of the played-minute rule are the six dead ones and Amazon 6686, which later resumed leveling (clvl 10 to 18) but never got the kill.
- Door-to-kill times of arms that did kill (V): Barbarian 331 to 2,539 virtual minutes (6 arms), Sorceress 20 to 2,186 (11), Necromancer 386 to 2,508 (6). A door budget short enough to save much also stops real kills; one long enough to stop none saves 4 percent.
- The bot's own invariants cannot do this job (V `internal/bot/invariants.go:48` and `:492`): `xp-frozen` counts only "in the field, not paused" and restarts while the hero is paused or parked; `economy-stall` (line 63) needs kills to continue. A hero paused in town with no gold and no ammunition trips neither, by design: paused is a legitimate product state. The judge of a lab arm has to be the runner, and the runner has only success stops (V `cmd/d2scenario/run.go:509-526`, `internal/scenario/official.go:20-34`).
- The minute-600 read of `stopread.sh` stops an arm with zero boss decisions. No Barbarian reaches the door before minute 1,312, so the read stops every slow class before its question starts. It is a Sorceress rule.

### A.6 The merge queue as the lab's road (V)

| Measure, 3 days, 209 items added, 192 merged | Value |
|---|---|
| Added to merged | median 10.2 min, p90 25.5, max 214 |
| Started to finished | median 7.5 min, p90 16.6 |
| Preflight | median 214 s, p90 346 (123 s for docs and 143 s for code items on 2026-12-20, on another gate host; S [merge-queue-profile-2026-12-20.md](merge-queue-profile-2026-12-20.md)) |
| Whole-repo `go test` | median 295 s (81 items); race gate median 118 s, p90 613 |
| By gate scope: docs-only 92 items | run median 4.2 min |
| one package 21 items | 8.9 min |
| scoped to about 147 packages or whole repo, 55 items | 11.2 min |
| a seed-register file in the diff, 12 items (several are that one JSON file alone) | 10.8 min, whole-repo gate each time; added to merged p90 41.5, max 127 |
| config-hash cards (`release/gates.json`), 12 items | 14.2 min, queued alone, each re-pinned by hand after the one before |

Failed attempts, same window (V `events.jsonl`, causes read in `attempts/*/notes` and gate logs): 30.

| Cause | Count | The branch's fault? |
|---|---|---|
| Preflight over its 300 or 600 s budget under load | 9 | no |
| Whole-repo gate failed on missing game tables after a gate wrapper change (`TestFloorsReport`: `d2data.mpq not found in /tmp/tmp...`; then `gear: tables not extracted`), 12-25 23:47 to 12-26 01:42 | 6 | no |
| Race gate: `panic: test timed out after 10m0s` in `internal/bot` | 2 | no |
| Windows gate: a file of the Go build cache vanished mid-run | 1 | no |
| Card or docs hygiene | 7 | yes |
| A real test failure in the whole-repo gate | 3 | yes |
| No local branch; CI red after the push | 2 | yes |

18 of 30 failures (60 percent) and 8.1 percent of all 222 attempts were not the branch's fault. The seed block of the recipe night (`agent/lab-cards-2026-12-26b`, one JSON file) failed twice that way: its notes read `gate_scope: whole-repo: data/seeds/heldout.d/recipenight1.json has no Go package above it and no package reads it by a literal path`.

The first recipe night, hour by hour (V queue records, worker log, lab and coordinator handoffs; EST):

| Time | Event |
|---|---|
| 12-25 14:56 | plan merged (test scope plan) |
| 18:28 to 19:27 | signals tool and three log-line cards merge |
| 20:08 to 22:13 | main CI red: two of the log cards pass the gate (game tables present) and fail CI (no tables). Queue held 2 h 05; the owner fix-forwards at 21:42 |
| 22:21 to 22:59 | evaluator, recipe checker, backfill, panel, pilot rows and a pilot fix merge |
| 22:42, 23:08 | the pilot itself: 12 runs in 2 min 33 s, then 6 in 80 s |
| 23:30 | arm lines merge; the recipe is re-pinned; blocked on the seed block |
| 23:47 to 01:42 | a gate wrapper change meant to end the tables mismatch breaks the gate (S coordinator log for the cause): 8 gate runs fail (2 batches, 6 single items), every code and data branch is refused for 1 h 55, and it takes two ops fixes and the owner's hand past 01:40 |
| 01:46, 01:56 | the two seed blocks merge |
| 02:05 | launch, two hours into the window. The recipe says cap 4,500 and read at 600; nothing enforces either |
| 02:07 | the card for the enforcement is written; it merges at 02:47 |
| 02:19 to 02:46 | Paladin 3 of 3 GREEN, 14 to 25 minutes each |
| 05:45, 06:50 | both Amazon controls RED at 6,000, dead since minute 123 and 249 |
| 08:46 on | Barbarian arms RED at 6,000 |

20 merges of this effort landed from the plan to the launch; the launch itself waited on three (arm lines, seed block, and a bot fix the pin wanted). In steady state a paired experiment costs 2 to 4 lab-side merges on top of the change under test: its card, its seed block, its arm lines (V: paldoorproof 3, baregoldproof 2, portalmsproof 2). 31 of the 193 merges of the window touched lab paths or the seed register; 66 lane-lab cards were created since 12-23 (29 Proposed, 26 Done, 11 Verify; V card front matter).

### A.7 The host (V)

- **Pace against load.** 8,942 one-minute pace samples of playing arms, matched to the gate host's load within 10 minutes (the queue records are the only load history): pace 16.3 virtual per wall minute at load under 20; 12.5 at 20 to 30; 10.0 at 30 to 40; 7.3 at 40 to 60 (0.45); 3.8 above 60 (0.24). 71 percent of the samples sit at load 30 to 60, 2 percent under 20. The mean pace of playing arms is 10.9 (15,275 samples): the same play at the idle pace needs 67 percent of the wall time, so about a third of every arm-hour is load (S).
- **Who uses the CPU.** Snapshot at 09:18 on 12-26, load 47, CPU pressure 69 percent over five minutes: `rustc` 378 percent (not this project: it has no Rust), five arms 349 percent (engine 193, bot 156: 0.7 core per arm), `pytest` 156 percent (at 09:43 every `pytest` process belonged to another project's worktrees or to a CI runner, V process paths), 90 `python3` processes 90 percent (whose, U). So other projects took more CPU than the arms. The arms run at nice 19 (V `andyrecert.sh:176`); the merge worker runs at nice 10 (V `ps`).
- **The gate moved onto the arm host.** Gate host per day (V `queue.jsonl`): the builder container to 12-16 (load at the gate median 2 to 14), the Windows PC lab 12-17 to 12-20 (it refuses while its owner uses it), the worker host from 12-21 (519 merges in 7 days; load at the gate median 26 to 38, maximum 99). Preflight against load, 7 days: 88 s under load 20, 300 s at 40 to 60.
- **The temp volume.** The 32 GB tmpfs that holds the gate's temp dirs and every agent's scratch was 87 percent full at 08:52 (V worker log) and at 0 MB free at about 09:17 (V: my own tool call failed on it), then back to 87 percent.
- **Idle hosts.** At 08:57 `labrun hosts` showed the worker host at load 91, the builder container at 1.6, the lab Mac at 1.7 and the Windows PC lab idle with its gate open (V). [lab-routing-2026-12-05.md](../process/lab-routing-2026-12-05.md) sends Proving Ground rows to the lab Mac first and "the desktop worker last"; the current lab and coordinator handoffs do not name `labmac.sh` or `labwin.sh` once (V grep).
- **The lab's own rounds.** [lab-lane.md](../process/lab-lane.md) has the lead run the short tests in both table modes on every new code head ("passing in one mode and failing in the other is a finding") and keep `~/.cache/d2lab/index.tsv`. The index holds one line, dated 2026-12-16 (V). That round is the check that would have caught the 20:08 red main before CI did.

## B. Root causes, ranked, and what would falsify each

| # | Root cause | Evidence | What would falsify it |
|---|---|---|---|
| 1 | **Wrong unit of evidence.** The lab asks attempt-level and mechanism-level questions with arm-level pass or fail at a cap | A.1, A.2, A.3, A.4 | Pooled attempt rates from stored arms that do not separate cases the arm verdicts confuse; or door-bench rates from saves that do not predict fresh-arm kill times across three classes |
| 2 | **No enforced budgets or stops.** Caps, reads and the start checklist are advisory scripts and prose; the launcher is a hand-edited shell file outside the repo | A.5, A.6 timeline; the 12-21 recommendation (S); 19 launch scripts in the coordinator's cache, 16 of them `sorcexp-launch*.sh` variants, plus `recipe-launch-RN1.sh` (V `ls`) | With a runner-enforced stall stop and caps, non-GREEN hours after the last milestone stay above half |
| 3 | **Experiments are coupled to main.** Seeds, arm lines and rows merge before a run; the gate and CI disagree; one config hash serializes every knob card | A.6 | With a seed pool and manifests, lab-side merges per experiment stay above one, or launches still slip with zero merges needed |
| 4 | **A shared host with the lab at the bottom.** Arms at nice 19 beneath gates, preflights and other projects; the gate moved in on 12-21 | A.7 | One night with eight cores reserved for arms and the median pace stays under about 14 |
| 5 | **Main moves faster than the lab reads.** 88 merges between two control readings; no reading is compared with the last | A.3 | Canary metrics that do not move across pins over two weeks |
| 6 | **Known failure states are not kept as cheap regression rows**, so long arms rediscover them | Six dead arms with one signature over two nights; four of the seven Amazon arms started after it was visible in a running log (S from start times) | New stuck arms that mostly show new signatures |
| 7 | **The role split puts experiment definitions on the code path.** The lab lead may write nothing tracked (V `lanes/lab/CLAUDE.md:8`), so every arm line is card, worker, preflight, queue; the launcher escaped into a cache dir | A.6 counts | Time from question to first run stays in hours after the lead may write manifests |
| 8 | **Verify holds cards no experiment can close** (63 never-closable, 56 outcome; S [verify-proof-classes-2026-12-26.md](verify-proof-classes-2026-12-26.md)), which inflates the lab's demand | section C.7 | The lab's request list does not shrink after reclassification |

What the owner and the coordinator got wrong, plainly:

1. RN1 launched before the tool that enforces its own recipe existed; the enforcement card was written two minutes after the launch (coordinator).
2. Two Amazon controls were started on a pin without the fix for the deadlock that the previous night's arms had shown (coordinator and lab; the fix merged at 04:13, after the launch).
3. A gate wrapper change was deployed on the evening a launch waited on six merges (coordinator and ops; the owner merged it).
4. The recipe tooling was built and first used on the same day; two of its cards broke CI.
5. Seed blocks went through the whole-repo gate one experiment at a time: 12 merges in three days.
6. The 12-21 process review was ordered "implement all of it"; the queue items were, the lab's stop rule stayed advisory for three more nights (about 240 RED and 96 VOID arm-hours since 12-23, V ledgers).
7. The R1 rung was defined on 12-23 as the Radament kill and redefined on 12-24 as the Act 2 entry while arms ran: about 60 arm-hours were spent after the event that now defines the rung (owner decision; the redefinition was right, the cost was not counted).
8. "Full use of the worker host" was granted on 12-20 without a reserved share, and the gate moved there within a day; no one owns the host's budget across projects (owner and coordinator).
9. `rowmetrics.py` has counted boss runs per hero since 12-11 and its panel since 12-22 (V `git log -S`); the coordinator and the lab kept reading arm kills.
10. The coordinator's handoff file was 943 lines at 09:00 against its 40-line rule (V `wc -l`): the coordinator is the lab's message bus.

## C. Redesign

### C.1 The unit-of-evidence model

An experiment is a record written before the first run: one question, its unit, n, the maximum cost in slot-minutes, the decision rule, the control, the label the claim needs, the pin and the seeds. Six units; take the cheapest whose "answers" column holds the question.

| Unit | Answers | What runs | Max cost | Decision rule | Label |
|---|---|---|---|---|---|
| **U0 read** | "did X happen, how often, at what rate" on arms that exist | the assert table, the signals panel and a new **attempt table** (one row per boss run: boss, class, pin, knobs, phases, end class and cause, boss seen, clvl) pooled by class, pin and knob with Wilson intervals | no slot; minutes of CPU at nice 19 | PASS, FAIL or NOT-EXERCISED with the existing guards; a rate is quoted with its interval and its n of runs and of heroes | the arm's own |
| **U1 pilot** (S1) | "from state Y the rule fires, and does not without the change" | at most 5 virtual minutes; 3 seeds x (treatment, must-fail control) x 2 builds | 5 slot-minutes (measured 2 min 33 s for 12 runs) | every treatment run GREEN and every control run RED on the named assert; anything else means the row or the code is wrong | Unverified by construction: mechanics only |
| **U2 attempt bench** (S2) | "from this earned state, how often does one attempt succeed, and how does it end" | one boss attempt or one hop from an Earned save (`stop_on boss_killed_or_death`, the door bench that exists for the Sorceress); at least 3 heroes x 20 seeds | 2 slot-hours for 60 attempts (U until measured; a 5-minute pilot run takes 17 to 30 s) | kill per attempt and end-cause shares with intervals against the reference pin or the control knob; stop early when the interval excludes the reference | Earned when the save is EARNED-chain, the seeds are registered and the pin is on main |
| **U3 exercise arm** | feeds U0, mints milestone saves, surfaces stuck states | a fresh hero, capped at 1,200 virtual minutes | 1.3 slot-hours at pace 16, 2 at pace 10 | none of its own: it is input | Earned |
| **U4 outcome pair** | "change X moves a panel metric" (life lost per kill, potions per hour, deaths in the window) | 8 arms per side, one knob, one pin, shared control, read at minute 600, cap 660 | 11 slot-hours at pace 16, 18 at pace 10 | the gate written on the card before the run (R3 section 6.3 form); fewer than 8 per side is a read, never a verdict | Earned |
| **U5 canary** | "does a fresh hero of this class still reach its milestone, and how fast" (the control chart; gate and release claims) | one fresh arm per class every second night (rotating canary, owner decision 2026-12-28, F.1) to its next milestone, with a class budget and the stall stop | the class budget: 1.25 x the slowest kill seen on the last three pins (today: Paladin about 800 virtual minutes, Sorceress about 4,400, Necromancer about 4,600, Barbarian about 5,000) | time to each milestone against the rolling band of the class's last five canaries (one every second night, so a band spans about ten nights); two canaries outside the band open a bisect; the release rule (8 of 10 fresh) is unchanged | Earned |

Rules that go with the table:

- **Independence.** The hero is the unit. Twenty seeds on one save are twenty attempts of one hero ([variable-control.md](../process/variable-control.md) checklist item 5, V). A U2 claim names both numbers and needs three heroes or more.
- **No U5 for a lottery.** The launcher refuses a fresh long arm for a class that has no kill in its last 100 boss runs on the current pin family, or whose last arms ended on a stall signature with an open card. That class gets U1 and U2 until a bench shows kills. Today this rule stops the Barbarian (0 in 564) and the Amazon (the no-ammunition signature) and lets the Paladin, the Necromancer and the fire Sorceress run. A per-run rate floor would be wrong: the Sorceress kills in about 2 percent of her runs and 13 of her 22 arms still got the kill, because she makes many runs.
- **Cost is counted in slot-hours.** Virtual minutes stay the unit of budgets inside a run; the plan of a night and every "saved" figure is wall time.
- **What a fresh arm is for.** Exercise, saves, stuck states and the canary chart. It is no longer the instrument for a mechanism (U1), a boss question (U0 then U2) or an outcome at n under 8.

A standard night under this model (8 slots, 8.5 hours, 68 slot-hours): up to four canaries under the rotation of F.1 (seven classes over two nights; about 18,000 virtual minutes by today's budgets if none stops early; they double as exercise arms for their first 1,200 minutes), one outcome pair (10,560 virtual minutes), benches (2 slot-hours). That is about 50 slot-hours at pace 10 and 32 at pace 16 (S arithmetic, U until run). It yields per night: one chart point per class, one comparison at 8 against 8, attempt rates with n in the hundreds, asserts on one pin, and Earned saves for every milestone reached. RN1 yielded: Paladin 3 of 3, a Sorceress pair heading for 3 against 3, no Barbarian or Amazon reading.

### C.2 The least infrastructure that runs an experiment without touching main

1. **A manifest, written by the lab lead, outside main.** `manifest.json` per experiment in a lab directory under version control in the private ops repo: question, unit, pin, rows, knob, seeds drawn, caps, stop rules, decision rule. Its sha256 goes into `ARM.txt` and the ledger line before the first arm starts.
2. **A launcher in the repo, built once (lab lane).** It reads a manifest; makes a clean detached worktree at the pin; checks seeds, rows, knob declaration, budget against the measured pace and the start rules of C.1; exports the caps to the runner; starts through `agentrun.sh`; refills free slots from the manifest's queue; and at the end runs the evaluator, the attempt table, the signals, the snapshot promotion and writes one `RESULT.md`. It replaces the hand-edited launch scripts. `recipecheck.py` becomes its dry run.
3. **A seed pool.** One register file per week on main (for example 400 seeds), merged once. The launcher draws the next unspent seeds in order and appends (seed, experiment, manifest hash, time) to a spent ledger outside the repo before the start. No experiment waits for a seed merge again.
4. **Arm declaration in the manifest.** An arm carries the allowed baseline knob, its row's knobs and at most one treatment knob that has a `data/darklaunch/<knob>.json` row on the pin. That is R3's rule 4 ("one knob, declared in ARM.txt, control on the same pin") without an `arms.txt` merge per experiment. The `allow` and `dropped` lines of `arms.txt` (owner decision A3) stay on main and the launcher enforces them; only the per-arm lines move.
5. **Generic rows on main, merged once.** `seg.<class>.<milestone>.<goal>` and the door bench per class (card segrows, TASK-75892, is the start), `canary.<class>`, and the pilot family. An S1 row may live in the lab directory: it is Unverified whatever tree it comes from, so main buys it nothing until it has shown that it discriminates.
6. **Saves kept.** The wrapper keeps milestone snapshots in a pool and promotes the Earned ones at the end of the run with `d2splits promote -ledger` (the checks of `internal/splits/snap/promote.go` stay as they are). Every Earned arm, GREEN or RED, then leaves up to five saves per hero.

### C.3 How arms fail fast

- **Stall stop in the runner** (new `budget.stall`, beside `stop_on`): no experience gain over N played minute lines (300; A.5) ends the run RED with the reason "stalled" and a state signature (class, clvl, gold, potions, weapon and ammunition, step text). It is a verdict, not a VOID: the bot got stuck.
- **Caps enforced by the runner**, not by a poller the launcher may forget: the manifest's cap reaches the run as the budget, and a manifest whose cap cannot be enforced is refused. (`ANDY_CAP_VMIN`, card capenforce, is the bridge until then.)
- **Class budgets** for canaries from stored kill times (C.1), reviewed weekly; there is no flat 6,000.
- **Reads at milestones, not at minutes.** A decision read (the rule of `stopread.sh`: paused, stalled or no boss decision) is taken a fixed number of played minutes after the class's door split, not at minute 600 for every class.
- **Start rules** (C.1) do most of the saving: RN1's two Amazon controls (7.3 arm-hours) and six Barbarian arms (about 37) would not have started as fresh long arms.
- **A stuck signature becomes a row.** Each new RED-stalled signature gets a U1 row built from the logged state (the test scope plan's rule for setup realism: cite the log line). The bot then meets that state in minutes on every change instead of after two hours of some later arm.

### C.4 Seeds, pins, controls and provenance

Kept exactly: [run-labels.md](../process/run-labels.md) (Earned needs a runner judgment, zero writes after the start, a registered seed, a clean tree, a commit on origin/main, scored equip), the CRUTCH RULE, EARNED EVIDENCE, the release rule, the provenance classes of [test-heroes.md](../process/test-heroes.md), the promote checks, "a label is computed by the runner, never typed". The runner computes the basis from the checkout of the scenario directory (V `cmd/d2scenario/run.go:321` and `:1495-1525`, `cmd/d2scenario/official.go:52` and `:59`), so an Earned run keeps needing its row and its seed on main at the pin. The design meets that with generic rows and a pool, not with an exception.

Changed, and I say so:

1. **Where the claim text lives.** Today each seed block carries its claim on main before any run. With a pool, the seeds are still registered on main before any run, but the claim moves to the manifest, whose hash is recorded before the first arm. This is a relaxation of where the pre-registration is published, not of the label rule. Owner question F.2.
2. **Arm declaration** moves from `arms.txt` to the manifest plus the dark-launch row (C.2 item 4).
3. **One pin per experiment** replaces "one pin per night": a night may hold experiments on different pins; no comparison ever spans two.
4. **The control is standing.** The canaries are the rolling control of every class; a U4 pair brings its own control of 8.

Not changed but worth knowing: a save promoted from a run that was stopped on purpose is labelled "run not judged" and is refused as Earned evidence (V `internal/splits/snap/promote.go:17-35`). A RED arm that ran to its judged end is Earned and its snapshots promote as Earned. The cheapest Earned saves therefore come from full arms, which is one more reason to stop deleting them.

### C.5 How the merge queue stops blocking the lab

1. The lab stops needing it per experiment (C.2 items 1 to 5): from 2 to 4 lab-side merges to none.
2. **A scope rule for lab data** in the queue's gate scoping (ops repo): a diff confined to the seed register, `arms.txt` or scenario rows runs the data checks (`data/seeds/check.py`, `d2scenario smoke` and validate, `knobs3way.sh check`), not the whole-repo Go gate. V today: such a file "has no Go package above it" and falls back to the whole repo.
3. **The gate and CI run the same environment.** Done in the night of 12-26 on the third version of the wrapper; the lab's two-mode round ([lab-lane.md](../process/lab-lane.md) item 1) is the standing check, and it is not running (A.7).
4. **Gate and preflight CPU off the arm host, or a reserved share for arms.** Options in section E; the choice is the owner's (F.4). The gate no longer needs game tables, which removes the game-data objection of [digitalocean-lab-feasibility-2026-12-23.md](digitalocean-lab-feasibility-2026-12-23.md) for a gate host. Moving the gate would have avoided 11 or 12 of the 18 false failures (budget and race timeouts, perhaps the cache one), not the 4.0 hours of the launch evening, which were environment mismatch.
5. **The config-hash chain.** Every knob card must bump `release/gates.json` `config_hash`, so they queue alone and each is re-pinned by hand (V [coordinator-runbook.md](../process/coordinator-runbook.md) line 117; four of six such cards were still waiting at 09:20, S coordinator log). Writing the hash at merge, as the generated files are, keeps the release check and removes the chain. This is the road the lab's fixes travel, so it belongs here; it changes how a config change is acknowledged at release time, so it needs a ship-lane proposal and the owner's yes (stage 2, card cfgpin).
6. **No queue or gate deploy on a launch evening**, and launch inputs frozen by 21:00: a coordinator rule, free.

### C.6 Role split

The rule "the lab lead fixes nothing" protects one thing: the tester does not change the thing under test or the judge. Keep it for bot code, `cmd/d2scenario`, `internal/scenario`, goldens and rows on main. Give the lead the test plan:

- The lead **may write** manifests, lab-directory S1 rows, the spent-seed ledger and results, and launches only through the launcher.
- The lead **briefs its own tooling worker** (one at a time), like the other lane leads, for lab-lane paths. Today a lab tooling failure is a card the coordinator briefs a worker for; 26 lane-lab cards were closed since 12-23, each through the coordinator.
- A **mechanical reader** (Haiku) runs U0 after every night and on request: evaluator, attempt table, chart, signature list. It decides nothing.
- The coordinator stops relaying arm status. The night's product is one `RESULT.md` per experiment and one chart; the handoff points to them.
- What the worker pattern needs: the launcher and the manifest schema (so a worker changes a tool, not tonight's run), a fixture set of stored minute rows and boss-run lines for offline tests of stop rules and tables, and the scope rule of C.5 so a lab-tool merge is a short merge.

### C.7 The Verify backlog

344 cards are in Verify (V front matter on this branch: 30 older than 30 days, 108 of 15 to 30 days). The proof-class doc counts 63 never closable by oracle or arm and 56 outcome cards (S).

**The 63.** They are not lab work and should leave Verify in one board batch:

| Kind (my reading of the doc's table, S) | About | Move |
|---|---|---|
| Process and tooling ("the next 5 queue adds show ...") | 20 | the coordinator closes each on the queue event or log line that shows it in use; `verified: offline` |
| Owner-read docs and decision records | 10 | Done when read; else Deferred with `waiting-owner` |
| Platform, packaged app and UI on a real bot | 25 | Done; the live line goes to the release checklist ([live-checks.md](../live-checks.md)) and is run once per release candidate on the lab Mac and the Windows PC |
| Soaks, away runs, frozen or superseded | 8 | Deferred with the trigger named |

**The 56.** Sort by which unit can close them: boss and door cards go to U0 and U2 (the attempt table reads them tonight); panel-window cards go to U4, at most one or two per night; rate-over-hours cards are read on the canary chart as "bundle, not attributed". 56 pairs at 18 slot-hours are about 1,000 slot-hours, fifteen full nights: not every outcome card gets an experiment. Proposal: a work-in-progress limit of ten outcome cards, ranked by the owner's priorities; the rest are marked "merged, outcome not measured" and Deferred with the trigger "the chart metric it names leaves its band". Owner question F.5.

## D. Staged plan

Sizes are worker-hours (U). Lanes by `tools/lanes/check.py --lane-of` (V for the paths named).

### D.1 Stage 0: tonight, no new code

| # | Action | Who; card if one is needed (lane, owns, size) | Exit |
|---|---|---|---|
| 0.1 | Promote the Barbarian `before_andariel` saves of RN1 seeds 6807, 6808, 6814. The wrapper deletes them when each arm ends; 6807 ended at about 09:20 and its folder is gone. Byte copies with matching manifest hashes are in `~/.cache/labdesign-2026-12-26/snaps-RN1-copy/` (V). `d2splits promote -root <copy>/<arm>/snaps -ledger <arm run>/out/ledger.jsonl <key> <corpus key>` | lab lead runs it; card for the provenance row (commons, `docs/probes/test-characters.md`, 0.5) | three Earned Barbarian clvl-18 door saves in the corpus |
| 0.2 | Until the wrapper keeps snapshots: copy `<run>/snaps` of every running arm at each tick | lab lead; no card | no Earned save lost tonight |
| 0.3 | Start no fresh long arm for the Barbarian or the Amazon. Run the door bench from the saves of 0.1 (first-fight rows; from the lab tree as mechanics evidence if card segrows has not merged) and the S1 pilots the owner listed | lab lead; card segrows exists | Barbarian attempt rates with their end causes, at least 60 attempts |
| 0.4 | Every arm tonight carries `ANDY_CAP_VMIN`: 1,200 for exercise arms, the class budget for the Paladin, Necromancer and Sorceress canaries. No arm without it | lab lead; no card | no arm at 6,000 |
| 0.5 | Send the attempt table of A.2 (`boss.jsonl`) to the hero and bot lanes with two questions: what cancels 73 percent of the runs, and what `void/harness` covers | coordinator; a card per answer if one is needed | an answer or a card per question |
| 0.6 | Register next week's seed pool as one data file | coordinator briefs a worker; card (commons, `data/seeds/heldout.d/labpool-2027w01.json`, 0.5) | no seed merge needed for a week |
| 0.7 | Rule for tonight and after: launch inputs frozen by 21:00; no queue, gate or ops deploy while a launch waits | coordinator; no card | written in the handoff |
| 0.8 | One pin per comparison; a cell under 8 per side is reported as a read | lab lead; no card | in tonight's launch notes |

### D.2 Stage 1: this week

| Card | Title | Lane | Owns | Size | Exit criterion |
|---|---|---|---|---|---|
| attempts | attempt table and pooled rates with intervals | lab | `tools/provingground/rowmetrics.py`, `asserts/evaluate.py` and their tests | 4 | over the three nights it reproduces 2,276 runs and the table of A.2; a night report prints kill per attempt by class, pin and knob |
| stallstop | runner stall stop on played minutes, verdict RED with a state signature | lab | `cmd/d2scenario/stop.go` and a new stopper file, `internal/scenario/official.go`, `scenario.go`, tests | 5 | replay over the stored minute rows: fires on the seven arms of A.5, on none that later kills; one live arm |
| snapkeep | the wrapper keeps milestone snapshots and promotes Earned ones at the end | lab | `tools/provingground/andyrecert.sh` and its test | 2 | after one night the corpus has an Earned save for every class and milestone an arm reached |
| labpool | weekly seed pool, allocator, spent ledger | lab (data file is commons) | `data/seeds/heldout.d/labpool-*.json`, `tools/provingground/seedpool.py`, `recipecheck.py`, tests | 3 | an experiment draws seeds with no merge; a double draw is refused; the label still reads registered |
| expmanifest | manifest schema and launcher with enforced caps, stops and start rules | lab | `tools/provingground/exp/` (new), `recipecheck.py` | 8 | a night starts from manifests with no hand-edited shell; dry run tested with fake slots; a manifest it cannot enforce is refused |
| segrows (TASK-75892, exists) | segment and door-bench rows per class from pool saves | lab | as on the card | 4 | door bench runs for three classes; first-fight rate reported with n of heroes |
| labscope | gate scope rule for lab data paths | ops (ops repo) | queue scope tool and its tests | 3 | a seed-only branch merges with gates under 2 minutes |
| gatehost | gates and preflights off the arm host, or a reserved CPU share for arms (after F.4) | ops, owner step | worker env, a slice or cpuset unit | 3 | load at the gate median under 10 for three days, or arm pace median 14 or more in the window |
| labrounds | the lab's two-mode test round as a timer on an idle host | lab, ops | a unit file and the round script | 2 | `index.tsv` gains a line per code head; a mode mismatch files a card before CI is red |
| verifysweep | move the 63 never-closable cards out of Verify | board | card files | 2 | Verify holds no card of those kinds |
| labpen | the lab lead may write manifests and brief a tooling worker (after F.3) | commons | `lanes/lab/CLAUDE.md`, `docs/process/lab-lane.md` | 1 | the lane file says so |

Order: attempts, snapkeep and labpool first (no decision needed, each pays the next night); stallstop and expmanifest next; the rest after the owner's answers. About 37 worker-hours.

### D.3 Stage 2: later

| Card | Title | Lane | Owns | Size | Exit criterion |
|---|---|---|---|---|---|
| canarychart | per-class control chart with a band and an alarm | lab | `tools/provingground/` chart tool and its test | 6 | the Barbarian change of A.3 would have alarmed on its second night when replayed on stored data |
| cfgpin | write `config_hash` at merge (after a ship-lane proposal and the owner's yes) | ops, ship | the merge step (ops repo), `tools/ci/cfgpin_check.sh` | 4 | two knob cards merge the same hour with no re-pin |
| sigrows | a stalled signature becomes a U1 row from a template | lab | `tools/provingground/scenarios/` rows, a generator and its test | 5 | the Amazon no-ammunition state is a row that fails on the 12-26 pin and passes with its fix |
| labhosts | S1 and S2 on the lab Mac and the Windows PC lab again, with a one-seed twin check per host | lab, ops | the launcher's host table, `tools/labmac.sh`, `tools/labwin.sh` | 6 | benches run off the worker host; outcome classes agree across hosts |
| benchcheck | does the door bench predict fresh arms | lab | a probe doc under `docs/probes/` | 4 | bench rate against canary kill time for three classes; if it does not, root cause 1's falsifier fired and U2 is demoted to mechanics |

### D.4 Risks

| Risk | Guard |
|---|---|
| The door bench measures a state play does not reach (a full kit at the door) | saves come only from Earned arms; card benchcheck; report the hero's potions and gold with every rate |
| Attempts of one hero are counted as independent | the table prints n of heroes beside n of runs; a claim needs three heroes |
| The stall stop hides a slow recovery (Amazon 6686 resumed after it would have fired) | the signature goes to a U1 row; one canary per class runs without the stall stop each week |
| A seed pool invites picking seeds after the fact | draws are in order and logged with the manifest hash before the start; the checker refuses out-of-order use |
| The lab lead's pen drifts toward the judge | the lane file lists what it may not touch; rows on main, goldens and runner code stay worker cards |
| Fewer fresh arms means fewer surprises found | the canaries stay nightly for every class that passes the start rule; exercise arms keep the first 1,200 minutes of every class |
| My numbers come from three nights | section G; the cards' exit criteria re-measure |

### D.5 What we stop doing

Fresh 6,000-minute arms as the default experiment. Any arm without a runner-enforced cap. Arm kills as a comparison metric under 8 per side. A seed merge per experiment. Launch scripts edited by hand in a cache directory. A control arm for a class with an open known loop. Budgets and savings counted in virtual minutes. Gate or queue deploys on a launch evening. A coordinator log as the lab's result channel.

## E. Options compared

Build cost in worker-hours (U). "A night" is 8 slots for 8.5 hours.

| Option | Build cost | What a night costs | What a night answers | Main risk |
|---|---|---|---|---|
| **0. Do nothing** | 0 | 41 to 192 arm-hours per night folder (V: AD 41, AF 192, RN1 51 at the read with four arms running) | 19 to 27 percent of hours reach a GREEN verdict; cells of 1 to 3; asserts read afterwards | regressions like A.3 stay unflagged; the owner keeps paying evenings like 12-25 |
| **1. Fail fast only** (stall stop, enforce the recipe's cap and read) | 7 | 9 percent less from the stall stop; up to half less if caps of 1,200 to 4,500 hold | the same answers for less; still arm verdicts | the minute-600 read stops slow classes before the door (A.5) |
| **2. The coordinator's five** (abort on no progress, cloud and path-scoped gates, short segments as the default, a scratch lane, builds off the host) | 30 to 40, plus cloud money | lower, U | segments answer first-attempt questions; the scratch lane removes merges; the host is freed | a 300-virtual-minute abort fires on 28 arms, 6 of which later got the kill (A.5); a segment under 90 minutes cannot see a door-to-kill loop of 331 to 2,539 minutes; a cloud gate fixes about 12 of 18 false failures and none of the 4.0 hours of 12-25 |
| **3. This redesign, stages 0 and 1** | about 37 | at most 68 slot-hours, planned | attempt rates with n in the hundreds; one outcome pair at 8 against 8; a chart point for each class every second night; asserts on one pin; a growing save pool | F.1 answered 2026-12-28, needs F.2 and F.3; the bench's validity is U until card benchcheck |
| **4. Shrink the lab to canaries and pilots** | about 10 (stall stop, snapkeep, pool) | 20 to 30 slot-hours | a regression alarm per class; mechanism verdicts in minutes | the 56 outcome cards never close; tuning rests on log reads alone |
| **5. Rent machines for the arms** | 24 to 31 and 180 to 360 USD a month (S, the cloud feasibility study) | more slots | more arms of the same kind | does not touch causes 1 to 3; game data on a rented machine is the owner's call |

My recommendation is option 3, and option 4 is its fallback: stage 0 and the first three stage 1 cards are common to both, so the choice can wait a week. Option 2 is close to option 3; the differences are the unit (attempts and benches before segments as a default), the stop rule (played minutes), and where the queue problem is solved (remove the lab's merges first, move the gate second).

### E.1 The coordinator's five suggestions, checked against the data

| Suggestion | Verdict | Why |
|---|---|---|
| 1. Early abort on no progress (no clvl or kill gain for 300 virtual minutes, or a Hard invariant after minute 120) | keep the idea, change the clock and the place | On the virtual clock it fires on 28 arms and 6 of them later got the kill; on played minutes it fires on 7 and none did (A.5). A kill gain is no progress signal: a stuck Barbarian keeps killing. No Hard invariant sees a hero paused in town (`internal/bot/invariants.go:48`, `:492`). It saves 9 percent, not the bulk. It belongs in the runner |
| 2. Merge gates on the cloud box, and path-scoped gates | the path scope now, the host second | A seed file in the diff sends a branch through the whole-repo gate (12 merges in three days, A.6). Another gate host would have avoided 11 or 12 of the 18 false failures and none of the 4.0 hours of 12-25. Taking the lab's merges away comes first (C.5) |
| 3. Short segment rows from earned saves (under 90 virtual minutes, 10 or more seeds) as the default unit | yes for first attempts, not as the default for everything | Door-to-kill takes 331 to 2,539 virtual minutes in arms that do kill (A.5): a 90-minute segment sees the first attempts, not the loop. The default is the read (U0), then the attempt bench (U2). Ten seeds on one save are one hero. The saves must stop being deleted first (A.4) |
| 4. A lab scratch lane, so a night needs no merge | yes, as manifest, seed pool and generic rows | A scratch tree alone gives Unverified, because the label is computed from the checkout that holds the row and the register (C.4). That is fine for pilots and wrong for Earned runs, which need the pool and the generic rows on main once |
| 5. Builds and preflight off the worker host | yes, or a reserved share for the arms | An arm is 0.7 core at nice 19; the largest consumer in my snapshot was another project's compilers; pace halves at load 40 to 60; three lab hosts sat idle (A.7) |

## F. Owner questions

1. **Unit of evidence.** ANSWERED 2026-12-28 (source: the owner, via the coordinator). Question asked: may boss cards and day-to-day class readiness be decided on attempt-level rates (stored arms, then door benches from Earned saves), with fresh full arms kept as a canary per class and for the release gate? Decision: yes, attempt-level rates ARE accepted as evidence for boss cards and class readiness. The canary rotates: each class gets a fresh canary every second night (not every night); the long classes (Sorceress earned, Barbarian, Necromancer) start first; runs may carry into the day. The release rule (8 of 10 fresh heroes) is unchanged. The night layout is in "Night plan under the rotating canary" below.
2. **Seed pool and arm lines.** May seeds be registered as a weekly pool on main, with each experiment's claim text and its arm declaration in the manifest and the manifest hash recorded before the first arm, instead of a claim block and an `arms.txt` line on main per experiment?
3. **The lab lead's pen.** May the lab lead write manifests and lab-directory S1 rows (never bot code, runner code, goldens or rows on main) and brief its own tooling worker?
4. **The host.** Which of these: (a) reserve a CPU share for arms on the worker host in the night window and keep other projects' builds out of it; (b) move merge gates and preflights to the lab Mac (free, but it tests macOS where CI tests Linux), the builder container (Linux, 6 CPUs and 8 GB; the gate left it after it hard-locked, S coordinator log) or the cloud build box (Linux, 32 vCPU, about 0.60 USD an hour on spot by the host list, U); (c) accept today's pace. I would do (a) now and (b) with the cloud box only if false failures stay above 5 percent after it.
5. **Verify backlog.** May the 63 never-closable cards leave Verify as in C.7, and may outcome cards be capped at ten in progress, with the rest marked "outcome not measured" and Deferred on a named trigger?

Left out on purpose: writing `config_hash` at merge (C.5 item 5) also needs the owner, but the ship lane should bring it with a proposal first (stage 2, card cfgpin).

### Night plan under the rotating canary

Rule (owner decision 2026-12-28, F.1): each class gets a fresh canary every second night, so a two-night rotation covers all seven classes. Long classes start first in their night; a run may carry into the day. At most 4 arms at once (V: the slotkeeper's usual number and its handoff cap, `docs/probes/arms-on-orrery-requirements-2026-12-28.md` section 14(f)). New starts are refused when free disk is under 52 GB (V: same doc, section 2 and item 6 of section 8). Wall times are the observed minimum to maximum of finished arms (V: same doc, section 14(a)); the Sorceress figure of about 490 minutes is the owner-side estimate named in the brief and has no per-arm sample in that table (U).

| Night | Start order (long first) | Observed arm wall min | Start slot |
|---|---|---|---|
| A (odd) | 1. Sorceress (earned) | about 490 (U) | slot 1, at launch |
| A | 2. Necromancer | 70 to 197 (V) | slot 2, at launch |
| A | 3. Druid | 25 to 91 (V) | slot 3, at launch |
| A | 4. Paladin | 10 to 17 (V) | slot 4, at launch; its slot is free after 17 minutes at most for a spare arm or a pilot |
| B (even) | 1. Barbarian | 267 to 324 (V) | slot 1, at launch |
| B | 2. Amazon | 158 to 203 at the 4000 vmin cap, 25 to 59 at the 1000 cap (V, lever nights are not canaries) | slot 2, at launch |
| B | 3. Assassin | 29 to 115 (V) | slot 3, at launch |
| B | spare | none | slot 4: S1 pilots or door benches; a re-run of a canary that hit a harness void |

What this gives (S, arithmetic on the table). Night A: the Sorceress is the long pole at about 8.2 hours, the Necromancer ends within 3.3 hours, the other two within 1.5 hours; three of four slots free up after the first hours. Night B: the Barbarian is the pole at 4.5 to 5.4 hours and the others end within 3.4 hours. Both nights fit inside the 8.5-hour night of C.1 except the Sorceress, which may carry into the day (the owner allowed it); an arm over 8 hours needs the Release button of the arms doc (V: its section 14(f)). Each class then gets a chart point every second night, so the band of A5 rests on five canaries over about ten nights (S). The grouping is my choice (U): the three long classes start first in their night, with the Sorceress and Necromancer together on A and the Barbarian on B so that neither night exceeds 4 arms; the rotation itself is the owner's rule, not a measurement. Swapping Druid and Assassin changes nothing material.

Not decided here (U): which night is A (the first night after merge), the per-class cap values (A.5 and U5 keep 1.25 x the slowest kill on the last three pins), and the per-arm disk growth, which the arms doc does not give; the 52 GB floor stops new starts only, and a Sorceress run carrying into the day is judged by the same handoff rule (stop new starts at 50 GB, compress, delete nothing, V arms doc section 2).

## G. Method, limits and dead ends

- **Reproduce.** `~/.cache/labdesign-2026-12-26/` on the worker host: `inv.py` (run folders, ledgers), `minutes.py` and `batch.sh` (minute, pace and death lines per arm into `min/*.tsv`), `arms.py`, `splits.py`, `where.py` (A.1), `rules.py`, `rules2.py` (A.5), `boss3.py`, `boss4.py` (A.2, A.3), `mq.py`, `mq2.py`, `merges.py` (A.6). The same folder holds the snapshot copies of D.1.
- **Partial arms.** Six RN1 arms were running when read; two ended during the session (Sorceress 6823 GREEN at 1,337 virtual minutes, Barbarian 6807 RED at 6,000 with no kill). Their rows are as read, not updated.
- **Attempt counts.** `boss run` lines, not fights: about one run in six never sees the boss. Kills logged as `killed` are 37; 40 arms got the kill by split, by area or by a GREEN verdict on an Andariel row (three kills landed outside a run line). End causes are the bot's own classes; I did not read the code that sets them, and I did not find what `void/harness` covers.
- **The regression of A.3** rests on 16 arms, different seeds, and attempts that are not independent. It is a reason to run a door bench on two pins, not a finding about the bot.
- **Load.** The only load history is the queue's own records, so each pace sample is matched to a load reading up to 10 minutes away. The CPU split is one snapshot.
- **Stop-rule simulation.** "Later got the kill" is the only error I can count; an arm stopped early might also have produced asserts or saves it now would not.
- **Not measured.** Worker and agent hours per experiment (I counted cards and merges, not sessions). Bench cost and validity (no Barbarian bench has run). Whether the builder container can carry the gate again. The older nights before 12-24 at log level (ledgers only).
- **Dead ends.** The `labrun` log folder has no uniform host line, so jobs per host could not be counted from it. `stopread.sh`'s read could not be scored on these arms: their `SIGNALS.min600.json` exists only where the panel was run by hand.
- **Not done.** No file outside this doc and its card was written in the repo; nothing was queued or pushed. Outside the repo I wrote only my scratch folder, which includes the snapshot copies; I took them because the originals were about to be deleted, and I say so here.
