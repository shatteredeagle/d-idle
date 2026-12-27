# Lab trust report: what the harness can and cannot see

> status: current (card labtrust, TASK-75936, third pass 2026-12-26). Facts from the lab lead's run records, the trust arena design review and an independent review of this report, all of 2026-12-26. Docs only, not run live by this card. Append later entries to the Update log at the bottom.

Short version: on the manifest path the cap, the stall block and the minute-600 stop have each fired as designed in the few arms that tested them (cap 5 arms, stall 1, stop 2). The door bench path has none of the three. The door bench on the slow campaign hero (`sorc-earned-before-andariel-2730`) cannot tell a good bot from a bad one. A different arena (fast Sorceress heroes with a pack-buffer ladder) discriminated on 12-22; it is not yet re-measured at today's bot binary, and repeatability has not been measured on the arena heroes (it is weaker on the slow hero and the Paladin). Until the arena is re-measured and the acceptance rule in section 8 passes, no kill-rate or variant claim comes from the door bench.

Tags: M recomputed from stored run records, J reasoned, PENDING a run is not finished. M tags in this file are taken from the lab lead's records and the reviews; this card recomputed nothing. Kill means the runner's verdict (status GREEN), the one definition used here. "Pin" means the bot binary (bot_sha256); the engine pin e882f88b did not change between 12-22 and 12-26.

## 1. Door bench on the 2730 hero: FROZEN as evidence

Verdict (this hero only): it cannot discriminate.

- Why: the 2730 save has only the Outer Cloister waypoint. The hero walks about ten levels, makes a per-cell median of 4 to 15 town-portal trips and runs 2 to 433 virtual minutes (0.5 to 27 wall minutes). It is a slow campaign, not a fight. 20 of 63 no-change runs (baseline, noop-a, noop-b, four batches on four bot binaries) never fought the boss (M).
- Known-bad run (KB), VOIDs excluded: baseline 3/6, chicken-high 3/8, no-kit-nogold 1/7. Wilson intervals overlap. Per started run the same cells read 3/10, 3/10, 1/10. Bootstrap (seed 7, 2000 resamples) of the median difference against baseline includes 0 for life lost (chicken-high -32..+57, no-kit-nogold 0..+60) and run length in virtual minutes (chicken-high -150..+10, no-kit-nogold -87..+166).
- A/A passes only trivially: Paladin 10/10 is a ceiling (61 of 62 kills across all stored door runs, M); Sorceress n=8/8/8/6 has no power. At n=10 per cell two cells separate only above about 60 points (J).
- Barbarian at the door: 0 of 39 kills. A floor, useless for trust tests.
- Today's four batches (AA, BAD, EXT, KB) each ran a different bot binary; their cells are not comparable across batches.

## 2. Known-bads that failed, and why

- chicken-high (chickenPct 45) is not a known-bad for kills. The knob was applied and changed behaviour: the hero left at a median 45% life against 25% (M). It did not leave more often: 11 chicken decisions against 18 over 10 runs each, 1.9 against 2.0 per 100 virtual minutes (M). Deaths become re-entries, not losses.
- Stage removals (potions-low, no-kit, half-life) are re-bought: the bot's town chores heal, restock the belt and the TP tome from about 2700 gold. The no-kit hero's first log line is an emergency town trip that buys the kit (M). Pooled control 9/24 vs potions-low 0/6; BAD baseline 2/6, no-kit 2/7, half-life 3/7; all bootstraps include 0. "Undone" is true of the mechanism; the data are underpowered, not proven equal.
- Stage additions are not undone, but they are not left alone either: on the fast heroes every run shops in town in its first seconds (minor potions, scrolls), re-lays the belt, can empty staged potions out of it, and drinks on the walk (M, bot logs of the recheck). A rung is "pack buffer at game start", not a known kit at the door. The ladder still orders the rungs; kit-hp4 equals baseline because the bot buys that belt itself.
- no-kit-nogold survives but becomes a farming campaign (median 87 virtual minutes, max 433). Rejected.
- No knob-only known-bad has been measured yet. Candidates (cast gap, pack drink off, potion gap, tick rate) are J.

## 3. VOID is an outcome, not noise

'No boss decision for Andariel in N game minutes' is 9/30 (30%) in KB (baseline 4/10, chicken-high 2/10, no-kit-nogold 3/10); earlier runs 20 to 40%. The stop rule ends a run on the first death or park, so each of these is one or the other: 16 deaths on the walk, 18 parks, of 34 (M). On the slow hero it follows the seed: seed 7502 is VOID in 4 of 4 no-change runs, 7508 in 3 of 4 (M). Excluding VOIDs conditions on something a bad change can cause: the Nova build doubled the rate (14/70 to 28/70, M) on the fast heroes.

- Rule: a no-boss-decision run counts as a non-kill per started run (intention to treat) and its rate is reported beside the kill rate. On the slow hero this adds the same constant to both arms (no bias, less power), which is why it stays frozen.
- Classes assigned in advance:
  - leveler-kill: the runner calls the run VOID because the leveler, not the board, killed the boss ("killed by the leveler's plain clear"). It is NOT a kill and is counted as a non-kill. It is its own named class, always listed, with a sensitivity line (the rate if these were counted as kills).
  - A run where the boss and the hero die in the same second follows the runner verdict (GREEN is a kill).
  - A run ended by SIGTERM (stopped, capped, cancelled) is a harness fault, whether or not it wrote results.json. Harness faults (also: no `results.json`, runner exit other than 0 or 3, engine pin mismatch, slot failure) are excluded and re-run.
- Earlier numbers in sections 1 and 2 excluded VOIDs; read them as per engaged run, not per started run.
- `doorbench.sh summary` undercounts VOID: a first-fight loss sets end=died, so all 34 status-VOID rows in AA, BAD, EXT and KB carry end=died, none end=void (M). Tool fix owed (section 10).
- Causes on the slow hero, from 5 bot logs: 3 loop on a shut door Barracks to Outer Cloister with 'town portal failed: no town portal available' (card TASK-75937 voiddoor); 2 never go for the boss (leveling target unreachable plus gold shortage; 103 stalled-area gate skips farming Blood Moor; card TASK-75938 voidgate). Both bot-lane bugs, unfixed; the five logs are not named in the records (the count is the lab lead's). VOID rate after the fixes: not measured. The arena does not wait for them.

## 4. Candidate arena: fast Sorceress heroes with a pack-buffer ladder

Heroes sxm3010, sxn3010, sxo3010. They reach the Cathedral or Catacombs quickly and the boss in a short walk; about 1 wall minute per run. The three keys are three snapshots of one run and seed (level.fresh-andariel-sorc-b, seed 3010), so they are one hero lineage.

12-22 curve, kill per started run, n=30 each (M, bot binary 726329475b at tip 3ea1d04bec), runner verdict:

| Rung | Kill rate |
|---|---|
| baseline | 13% (4) |
| hp4 | 13% (4) |
| hp4mp4 | 30% (9) |
| pk4 (hp4mp4 plus 4 pack healing) | 63% (19) |
| pk4mp4 | 90% (27) |
| pk8 | 100% (30) |

Also kit-mid-hp3 40% (12/30) and potions-high 90% (27/30). The bot log line "boss run killed" counts hp4mp4 as 8 (27%); the assert counts 10 (33%); the readers disagree on 18 stored runs. At n=30 the hp4mp4 and pk4 Wilson intervals overlap under the runner verdict (17 to 48, 46 to 78).

- Per hero at pk4: sxm3010 4/10, sxn3010 6/10, sxo3010 9/10 (heterogeneity p 0.065, M). Same heroes in every arm; a stratified test costs nothing.
- Binary kill per started run separates the rung pairs at least as well as the boss-damage score (5 of 6 pairs by the runner verdict, three of them by a hair; M). Life lost wins 2 of 6. The kill bit is used because it is no worse and simpler.
- Today's bot binary NOT yet re-measured: the recheck (hp4mp4, pk4, pk8, 60 per arm) started 18:48 EST on 12-26 in doorbench-TRUST and is PENDING. No result is written here.
- Labels: the stage write is CHEATED, and the staged Super potions are not obtainable at this point of play (IMPOSSIBLE under the test-character rule). The run records do not carry that word: they say setup EARNED, label Unverified, and a belt-only or life-only stage (kit-hp4, kit-hp4mp4, potions-low, half-life) has no tag at all. Select staged runs by the row's pre.bench_stage, never by setup or tags. The arena calibrates the instrument; it is not evidence about play.
- Every door run records tree_clean false, on_main false, seed_registered false, which is why all are Unverified. The RUN.txt tip line therefore does not identify the code that ran; bot_sha256 does.
- Sample size at 60 per arm, under the section 8 rule (p < 0.05 and at least 20 points): about 89% power for a 30-point shift, 54% for 20 points, 32% for 15, 15% for 10 (J, exact binomial from 62%; runs sharing a seed are not independent, so the true figures are lower).

## 5. Repeatability: not measured on the arena

- 12-22, fast heroes: one bot binary (726329475b) run in two batches gave the same virtual length (to 0.2 minutes) in 30 of 30 runs and the same verdict in 29 of 30 (M). The two tips differ only in docs and backlog files.
- 12-22, slow hero, one binary, baseline vs fireball: 7 of 10 identical; the three long runs diverged (M).
- 12-26, one binary, baseline vs noop-a: slow hero 2 of 10 identical, Paladin 0 of 10 (M). There is no 12-22 Paladin pair on one binary to compare with, and no fast-hero pair today.
- Seeds still carry information today: 18 of 78 same-seed pairs on the slow hero have identical length, and VOID status agrees at phi 0.49; kill verdicts agree at phi 0.10 overall, 0.32 on one binary (M).
- Cause of the drop on the slow hero and the Paladin: unknown. The same-binary repeat probe on a fast hero (same hero, seed, variant and binary; parallel 1 vs 6; today's binary vs 726329475b) is RUNNING, result PENDING, and decides this section.
- Consequence: keep the paired design. Analyse unpaired and hero-stratified until the probe passes, and read intervals as too narrow, because runs that share a seed are not independent.

## 6. Manifest nights and harness parts

| Night | What it tested | Result |
|---|---|---|
| mn3 | 6 Paladin arms | 6/6 GREEN, Earned, writes after start 0. Proves the manifest path and label work; a ceiling, nothing about discrimination. |
| mn4 | cap | CLEAN. CAPPED at vmin 337 for cap 300 (ledger 358), rc 3 deliberate. |
| mn5 | stopread | Never fired: nothing wrote `SIGNALS.min600.json`; arms capped at 706 to 722 for cap 700. Fixed by card TASK-75935 (stopwire, merged). |
| mn6 | stall block | RED-stalled CHURN, rc 3, from a manifest. It fired on a Barbarian "Fighting in Stony Field" for 30 rows; whether that was a stall or farming is not recorded. |
| mn7 | stopwire live proof | Done. Both non-sentinel arms: READ1, STOP-READ1, STOP-ENFORCED, ended at virtual minute 620; sentinel capped at 703. The "passing arm runs on" branch ran only on the sentinel. |

- Cap works, late: 337 to 358 for a cap of 300, 703 to 722 for 700. Finding: a capped arm leaves a ledger line with verdict VOID (or BLOCKED at minute 0 for the sentinel), label Unverified, writes-after-start empty; it is not a judged line.
- Stall works. Stall v2 replay (lab lead's count, not recomputed here): 20 fired, 17 true stalls, 3 fires on runs that were not stalled. A fire ends a run RED, so a benign fire costs a healthy run.
- Stopread fires and stops by registered name (mn7, 2 arms). It rewrites its RUN.txt lines on every poll, a stopped arm leaves no rc line, and the ledger of a stopped or capped arm has no writes-after-start value.
- None of cap, stall or stopread exists on the door bench path (`doorbench.sh`): its only stops are kill, first death or park and a 600 virtual-minute budget.

## 7. Cost and capacity

- Slow-hero door cell: per-cell median run length 28 to 87 game minutes; the KB run (10 seeds per arm, 3 batches) took 2.4 h from first start to last end, at a load of about 18 at run start (4 to 29), for 194 run-minutes. Fast heroes: about 1 wall minute per run; the recheck ran 129 runs in 31 minutes, about 14 minutes per 60.
- The host load gate (below 30) starves the merge queue gate: a lab night and a merge cannot both run comfortably on the worker host (J, not measured).

## 8. What would make the lab trusted

Status: the ladder recheck is running (doorbench-TRUST, started 18:48 EST); nothing else has run. Order: repeat probe, recheck at today's bot binary, then the arena row, one reader and the trust set.

Pre-registration, stated honestly. Fixed before any TRUST result was read: the 3 fast heroes, blocks baseline+slot2, arms hp4mp4/pk4/pk8, the first (30-per-cell) rule. NOT fixed before: the amendment (VOID as non-kill, 60 per arm, 30-80% band, Wilson non-overlap) was written 18:57 EST after 31 of the first 38 started runs had finished; the single-kill definition and the power figures were fixed after that too. This recheck is therefore NOT a pre-registered test; it is a descriptive re-measurement. The rule for the next set goes into git with its hash before the first run (the driver should refuse to start without it: card to be filed). Re-run rule: one attempt per bot binary; a failed set is reported as failed; a second attempt needs a fresh seed block and is labelled second attempt.

Acceptance for the next set (60 started runs per arm, 3 hero keys x 20 seeds, blocks baseline and slot2). Kill: runner status GREEN; leveler-kills are non-kills (section 3). DIFFERENT: hero-stratified two-sided test p < 0.05 and a pooled difference of at least 20 points; otherwise NOT SEPARATED. One bot_sha256, one d2d_sha256.

1. Arena baseline pk4 between 30% and 80%; pk4 vs pk8 and pk4 vs hp4mp4 each DIFFERENT, in the 12-22 directions.
2. A/A (pk4 vs pk4 under a second label, same seeds, interleaved): reported as the difference with its 95% interval, not as a pass. Fail if DIFFERENT. One night shows only that the harness adds less than about 25 points (a 10-point artefact passes 85% of the time); keep a tally per night.
3. Repeat on blocks slot3 and slot4: NOT SEPARATED and inside 20 points.
4. A knob-based known-bad (K1 cast gap or K2 pack drink off) reads DIFFERENT with the treatment lower, a mechanism check shows the knob changed behaviour, and one confirming run on a fresh block agrees. Without it the label "trusted for knob-sized changes" is not given; the arena is "trusted for kit-sized changes only" and its header says so.
5. Guards: harness faults at most 5% of an arm and within 3 runs between arms; writes after start 0 apart from the declared stage; belt and pack counts at the first boss decision printed per arm; five same-seed repeats per batch with the count of identical lengths.
6. A perfect arena still fails this set about four times in ten (J), so a second attempt is expected; it follows the re-run rule above.

Passing licenses one sentence: at this bot binary the door bench on these three keys can see a change of about 25 points or more in kill per started run, in a Sorceress Fire Ball fight where the pack potion buffer is the lever. It licenses nothing about play, balance, a release, another class, a smaller effect or another bot binary. Until then, door bench output is mechanics evidence (does it run, cap, stall), not play evidence.

## 9. Not covered yet

- Seeds 7500 to 7509 have been used in nine batches since 12-22; every hero, rung and threshold here was chosen on them. A change tuned on this block is confirmed on a fresh one, and the block's VOID rate is a count of bad maps among 20 fixed maps, not a rate.
- The runner and exp/report.py disagree on whether the seeds are registered.
- The driver checks the engine pin by file name only; the sha256 is in results.json and the reader should print it and refuse a mix.

## 10. Tool fixes owed

Card to be filed: reportfix.

- `exp/report.py` counts every door run as a death (the stop rule is named boss_killed_or_death).
- It pools Paladin and Sorceress into one variant group ("baseline 13 of 16" is ten Paladin and six Sorceress runs).
- It prints a stopped arm (no rc line) as running.
- It does not refuse mixed tips or binaries, has no per-hero table and no test, and its kill is the assert, not the runner verdict.
- `doorbench.sh summary` undercounts VOID (section 3).

## Update log

Append entries below, newest last. One line each: date, what changed, link to the run or card.

- 2026-12-26: report created. mn7 PENDING. VOID fixes (TASK-75937, TASK-75938) not started.
- 2026-12-26: second pass. Door-bench verdict narrowed to the 2730 hero; fast-hero ladder named as candidate arena; VOID counted as non-kill; repeatability loss recorded. Ladder recheck at today's pin and repeat probe PENDING.
- 2026-12-26: third pass after an independent review: BAD baseline corrected, one kill definition (runner GREEN), leveler-kill class, repeatability section reworded, section 8 rule restated and the recheck marked as not pre-registered, mn7 recorded as done, section 10 added. Recheck and same-binary repeat probe PENDING.
