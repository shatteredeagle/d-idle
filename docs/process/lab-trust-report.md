# Lab trust report: what the harness can and cannot see

> status: current (card labtrust, TASK-75936, fourth pass 2026-12-26). Facts from the lab lead's notes and run records, the trust arena design review and an independent review of this report, all of 2026-12-26. Docs only, not run live by this card. Append later entries to the Update log at the bottom.

Short version: on the manifest path the cap, the stall block and the minute-600 stop have each fired as designed in the few arms that tested them (cap 5 arms, stall 1, stop 2). The door bench path has none of the three. The door bench on the slow campaign hero (`sorc-earned-before-andariel-2730`) cannot tell a good bot from a bad one. A different arena (fast Sorceress heroes with a pack-buffer ladder) is trusted descriptively for effects of about 30 points or more in kill per started run, at this bot binary, for a Sorceress Fire Ball pack-buffer and cast lever, as calibration only (CHEATED, stage-written; not play evidence). The recheck FAILED the written rule (section 4), the pre-stated repeat probe FAILED, so a seed is not a fixed outcome (section 5), and the sabotage panel found one working must-fail (K1, section 8). The 15 to 30 point band is untested. No kill-rate or variant claim comes from the slow-hero door bench.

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
- Recheck at today's bot binary (tip 4f10016767, blocks baseline+slot2, 60 started per arm, 0 harness faults, 0 leveler-kill, 4 no-engage; M, lab lead's notes), runner verdict:

| Rung | Kills | Rate (Wilson) |
|---|---|---|
| hp4mp4 | 27/60 | 45% (33-58) |
| pk4 | 37/60 | 62% (49-73) |
| pk8 | 47/60 | 78% (66-87) |

  Rule check: pk4 inside 30-80% PASS; order hp4mp4 < pk4 < pk8 PASS; non-overlapping Wilson FAIL for both adjacent pairs; DIFFERENT (p < 0.05 and at least 20 points) FAIL for both (17 points each, Fisher p 0.099 and 0.072); hp4mp4 vs pk8 is 33 points, p < 0.001. A/A, pk4 19/30 vs pk4@slot2 18/30: -3 points, 95% interval about -28 to +21, Fisher 1.0, NOT DIFFERENT (rules out artefacts of about 25 points or more only). Per hero at pk4: sxm3010 12/20, sxn3010 11/20, sxo3010 14/20. Control blocks differ by 20 points inside one arm of the panel (20/30 vs 14/30), so use both blocks.
  Verdict: FAIL as written. The curve is compressed from 12-22 (27/63/100 to 45/62/78). This is a descriptive re-measurement, not a pre-registered test (section 8).
- Labels: the setup is impossible (staged Super potions are not obtainable at this point of play), so CHEATED under the 2027-01-01 split (IMPOSSIBLE under the test-character rule). The run records do not carry that word: they say setup EARNED, label Unverified, and a belt-only or life-only stage (kit-hp4, kit-hp4mp4, potions-low, half-life) has no tag at all. Select staged runs by the row's pre.bench_stage, never by setup or tags. The arena calibrates the instrument; it is not evidence about play.
- The bench stops the bot with SIGTERM at the boss kill while a town trip can still start. Harmless per lane-bot; bench-stop-timing is a lab matter.
- Every door run records tree_clean false, on_main false, seed_registered false, which is why all are Unverified. The RUN.txt tip line therefore does not identify the code that ran; bot_sha256 does.
- Sample size at 60 per arm, under the section 8 rule (p < 0.05 and at least 20 points): about 89% power for a 30-point shift, 54% for 20 points, 32% for 15, 15% for 10 (J, exact binomial from 62%; runs sharing a seed are not independent, so the true figures are lower).

## 5. Repeatability: pre-stated probe FAILED; a seed is not a fixed outcome
Pre-stated probe, verdict first (M, lab lead's notes 2026-12-27; tree origin/main e3020cb20a, sxo3010 kit-hp4mp4-pk4, seeds 7500 to 7504, kill = runner GREEN). Rule: repeatable only if at least 4 of 5 seeds agree in both comparisons. Result: FAIL.
- P1A (23:50, parallel 1) vs P1B (23:56, parallel 1): run length within 0.2 virtual minutes on 2 of 5 seeds, verdict 3 of 5.
- P1A vs P6 (00:00, parallel 6): length 2 of 5, verdict 3 of 5. Confound check: P1A did not mix starts (the stopped 23:36 start left no finished run).
Post-hoc (labelled, run after the verdict):
- P1C (00:17, parallel 1) vs P1A: 2/5 length, 3/5 verdict; vs P1B 1/5 and 3/5; vs P6 0/5 and 3/5. P1B vs P6: 4/5 and 5/5.
- Q series (declared before running): seed 7503 alone, 10 runs back to back, 00:27 to 00:46: lengths 4.9, 9.3, 4.9, 5.0, 4.9, 9.3, 4.9, 9.3, 4.9, 9.3, all GREEN. Two trajectories (about 2120 to 2160 vs about 4720 to 4730 bot-log lines) alternate, 6:4, on an identical start state. A seed's outcome distribution can be mixed: seed 7503 gave a 40/60 split of run lengths (9.3 vs 4.9 virtual minutes), always a kill. Start state, stage writes, corpus mtime (Dec 22) and slot were checked identical; no hidden host or wall-clock state found. The hidden-state hypothesis was tested and withdrawn.
- Lead for the cause (M for the line, J for the reading): the first differing bot-log line is an asynchronous ordering line, 'save backup: written' vs 'state idle->in_town Binding hotkeys' at line 38 in P1A vs P1C; the 'ladder on' port lines for P1B vs P6 differ only by slot ports. That a timing race branches the trajectory is reasoned (J), not measured; what is measured is the 6:4 alternation of two trajectories.

Conclusions: repeatability is NOT supported at the 4 of 5 level. A seed is not a fixed outcome: repeats of one seed are independent draws from a seed-specific distribution. Single-run seed pairing is of little value. Per-arm comparisons need the 60-per-arm Wilson approach already used, with arms run concurrently; that approach remains appropriate.
- The 12-22 result (same binary family, 30 of 30 identical lengths) stays unexplained.
- Earlier numbers: the 12-26 probe at tip 4f10016767 (parallel 2, 5 seeds: 4 of 5 identical, "PASS") is one sample of a process that fails the same test today. Slow hero, 12-22 baseline vs fireball: 7 of 10 identical; 12-26 slow hero 2 of 10, Paladin 0 of 10 (M). 18 of 78 same-seed pairs on the slow hero have identical length and VOID status agrees at phi 0.49 (M): a seed carries some information, not a fixed result.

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
- Sidecars: the sidecar of the last mn8 arm started, was alive while the arm ran and exited by itself, unlike the mn7 sidecars, which outlived their stopped arms. Whether a sidecar may start outside its slice and whether it stops with its arm stay open in TASK-75952 (sidecarreap).
- Stopread fires and stops by registered name (mn7, 2 arms). It rewrites its RUN.txt lines on every poll, a stopped arm leaves no rc line, and the ledger of a stopped or capped arm has no writes-after-start value.
- None of cap, stall or stopread exists on the door bench path (`doorbench.sh`): its only stops are kill, first death or park and a 600 virtual-minute budget.

## 7. Cost and capacity

- Slow-hero door cell: per-cell median run length 28 to 87 game minutes; the KB run (10 seeds per arm, 3 batches) took 2.4 h from first start to last end, at a load of about 18 at run start (4 to 29), for 194 run-minutes. Fast heroes: about 1 wall minute per run; the recheck ran 129 runs in 31 minutes, about 14 minutes per 60.
- The coordinator's worker-pull cap (load below 30 when this was written; lab arms have no load gate since 2027-01-01, Q16) starved the merge queue gate: a lab night and a merge cannot both run comfortably on the worker host (J, not measured).

## 8. What would make the lab trusted

Status: the ladder recheck, the repeat probe and the sabotage panel (K1, K2, K3) have run (sections 4, 5 and below). K3 has run (below); the leaveTime panel has run (below). The arena row, the one reader and the trust set are not built.

Pre-registration, stated honestly. Fixed before any TRUST result was read: the 3 fast heroes, blocks baseline+slot2, arms hp4mp4/pk4/pk8, the first (30-per-cell) rule. NOT fixed before: the amendment (VOID as non-kill, 60 per arm, 30-80% band, Wilson non-overlap) was written 18:57 EST after 31 of the first 38 started runs had finished; the single-kill definition and the power figures were fixed after that too. This recheck is therefore NOT a pre-registered test; it is a descriptive re-measurement. The recheck of section 4 is the descriptive re-measurement meant here. The rule for the next set goes into git with its hash before the first run (the driver should refuse to start without it: card to be filed). Re-run rule: one attempt per bot binary; a failed set is reported as failed; a second attempt needs a fresh seed block and is labelled second attempt.

Acceptance for the next set (60 started runs per arm, 3 hero keys x 20 seeds, blocks baseline and slot2). Kill: runner status GREEN; leveler-kills are non-kills (section 3). DIFFERENT: hero-stratified two-sided test p < 0.05 and a pooled difference of at least 20 points; otherwise NOT SEPARATED. One bot_sha256, one d2d_sha256.

1. Arena baseline pk4 between 30% and 80%; pk4 vs pk8 and pk4 vs hp4mp4 each DIFFERENT, in the 12-22 directions.
2. A/A (pk4 vs pk4 under a second label, same seeds, interleaved): reported as the difference with its 95% interval, not as a pass. Fail if DIFFERENT. One night shows only that the harness adds less than about 25 points (a 10-point artefact passes 85% of the time); keep a tally per night.
3. Repeat on blocks slot3 and slot4: NOT SEPARATED and inside 20 points.
4. A knob-based known-bad (K1 cast gap; K2 is NOT EXERCISED) reads DIFFERENT with the treatment lower, a mechanism check shows the knob changed behaviour, and one confirming run on a fresh block agrees. Met by K1 on this binary (panel below); without it the arena would be "trusted for kit-sized changes only".
5. Guards: harness faults at most 5% of an arm and within 3 runs between arms; writes after start 0 apart from the declared stage; belt and pack counts at the first boss decision printed per arm; five same-seed repeats per batch with the count of identical lengths.
6. A perfect arena still fails this set about four times in ten (J), so a second attempt is expected; it follows the re-run rule above.

Sabotage panel (tree 4b709fa269, 60 started per arm, control rerun in the same batch; M, lab lead's notes): control kit-hp4mp4-pk4 34/60 = 57%.
- K1 pk4-slow-cast (combat.castGapMs 1200): 15/60 = 25%, 32 points lower, Fisher p 0.0007, DIFFERENT; mechanism exercised (casts per second 0.70 vs 1.01). PASS.
- K2 pk4-no-pack-drink (combat.fightRefillN 0 + combat.packDrinkPct 0): 40/60 = 67%, +10 points, p 0.35, NOT SEPARATED and NOT EXERCISED (pack drinks per run 9.5 vs 10.7): those knobs do not switch off pack drinking, another path drinks. Gives no information; a note goes to the hero lane.
- K3 (combat.potionGapMs 3000 on pk4, 60 started per arm over both blocks, control rerun interleaved, tree d5809fa3b5): control 37/60 = 62%, K3 35/60 = 58%, -4 points, Fisher p 0.85, NOT SEPARATED and NOT EXERCISED. Potions per 100 fight-seconds 3.85 vs 3.68: the drink rate did not fall. A 3000 ms gap allows about 33 drinks per 100 s and the bot drinks about 3.7, so the gap almost never binds. No conclusion about a potion-gap effect. The "median gap between potion: drank lines" measure is unusable (several log lines per drink within 0.03 s).
- Summary: of K1, K2 and K3 only K1 (castGapMs 1200, -32 points) is a known-bad. A CT-15 orrery window overlapped the K3 panel: 1 VOID in 120 runs, no outliers.
- leaveTime panel (combat.leaveTime 1 vs control, both with bot.castGuardMode 3; bench-only, owner authorised for this run, nothing promoted; kit-hp4mp4-pk4 stage, 60 started per arm over both blocks, 0 harness faults): 36/60 = 60% vs 36/60 = 60%, 0 points, Fisher p 1.0, NOT SEPARATED. Mechanism: town-portal log lines per run 8.98 vs 9.58 (equal), so INERT in this arena, as expected because leaveTimeDecide returns early for a staged boss fight. Licence: says nothing about leaveTime at the boss and nothing about its cost or benefit; it is NOT "no cost". The knob still needs the paired Earned arms of its enable criterion. Benefit side, descriptive only: mean lowest life per run 39.0 vs 35.7 (+3.3, bootstrap 95% -2.4 to +9.3, includes 0).

Standing must-fail: K1 combat.castGapMs 1200 on pk4, 60 started per arm over both blocks (baseline+slot2). One block cannot resolve 20 points (control blocks read 20/30 vs 14/30).

What trusted licenses: the arena is a Sorceress potion and cast instrument, trusted for effects of about 30 points or more in kill per started run, at this bot binary, Sorceress Fire Ball with the pack-buffer and cast lever. Its setup is impossible (stage-written), so CHEATED under the 2027-01-01 split: calibration only, not play evidence. The 15 to 30 point band is untested. It licenses nothing about play, balance, a release, another class, a smaller effect or another bot binary. The slow-hero door bench stays frozen; its output is mechanics evidence (does it run, cap, stall).

## 9. Not covered yet
- Seeds 7500 to 7509 have been used in nine batches since 12-22; every hero, rung and threshold here was chosen on them. A change tuned on this block is confirmed on a fresh one, and the block's VOID rate is a count of bad maps among 20 fixed maps, not a rate.
- The runner and exp/report.py disagree on whether the seeds are registered.
- The driver checks the engine pin by file name only; the sha256 is in results.json and the reader should print it and refuse a mix.

## Findings outside the arena question
- CORRECTED 2026-12-26 (eighth pass). Earlier claim, kept visible: ~~'d2d town portal attempt failed' 1580 lines in 419 arena runs, 81% 'd2d.sock i/o timeout', a real bug found by the lab, fix with lane-bot; the earned-arm lines reproduced at 5 to 30 times lower rate, so not an arena artefact.~~ Why it is wrong: the 81% family is mostly run-shutdown noise, not an in-run bug.
- Corrected finding (M, lab lead's notes; 60 arena runs, kit-hp4mp4-pk4, at a tree with the portalstep diagnostic, e3020cb20a):
  - 'd2d town portal attempt failed' 208 lines, 3.47 per run. 161 (77%) are 'key i' with [cause: terminated signal received], all in the last 60 s of the run log, plus 4 'move' with the same cause. The bench SIGTERMs the bot at the boss kill or first death, and the run context cancel shows as an i/o timeout.
  - In-run failures are about 0.8 per run: player dead 14, cancelled with nothing clicked 14, itemat [cause: bot: safety crowd-abandon] 7, character died 4, no object after the click 3, safety town-portal 1.
  - 'use-item verb unavailable' 108 lines: 56 terminated signal, 52 empty err.
  - Conclusion, agreed with lane-bot: mostly shutdown noise; in-run failures about 0.8 per run, by design per lane-bot. TASK-75950 (portalio) is retitled shutdown noise vs in-run, no bug. TASK-75937 (voiddoor) and TASK-75939 (barracksexit, merged) stand on their own causes.
  - Earned arms, measured (M, lab lead 2026-12-27; tree origin/main b0dd0a39e4 with the portalstep diagnostic; 3 Sorceress arms of level.fresh-andariel-sorc-b, seeds 129342 to 129344, capped at virtual minute 328, 303, 301): 58 failure lines in about 935 virtual minutes (6.2 per 100): cancelled nothing clicked 16, itemat [bot: safety crowd-abandon] 12, player dead 12, itemat [bot: safety town-portal] 7, character died 7, no object after the click 4. ZERO terminated-signal lines, no 'key i' lines, 3 of 58 in the last 60 s, 'use-item verb unavailable' 0.
  - Conclusion: the arena's 77% terminated-signal family is the arena's bench-stop path (SIGTERM at the boss kill or first death) and is absent on earned arms. The in-run classes are the same and the rate is the same order (arena about 8 per 100 virtual minutes, earned 6.2). The earlier "5 to 30 times lower on earned arms" compared shutdown noise without cause tags (mn3 and mn7 logs predate portalstep). The portal family is closed.
- No further real question for the arena was found among the dark Sorceress cast and potion knobs.

## 10. Tool fixes owed
Card to be filed: reportfix.
- `exp/report.py` counts every door run as a death (the stop rule is named boss_killed_or_death).
- It pools Paladin and Sorceress into one variant group ("baseline 13 of 16" is ten Paladin and six Sorceress runs).
- It prints a stopped arm (no rc line) as running.
- It does not refuse mixed tips or binaries, has no per-hero table and no test, and its kill is the assert, not the runner verdict.
- `doorbench.sh summary` undercounts VOID (section 3).
- The arena trust set (arenareport card TASK-75942, a future `tools/provingground/arena.py`) must include the K1 must-fail with the 60-per-arm, both-blocks rule.
- The kill-definition bug of card TASK-75944 (doorkill): GREEN and RED for the same boss-killed record (section 5).

## Update log

Append entries below, newest last. One line each: date, what changed, link to the run or card.

- 2026-12-26: report created. mn7 PENDING. VOID fixes (TASK-75937, TASK-75938) not started.
- 2026-12-26: second pass. Door-bench verdict narrowed to the 2730 hero; fast-hero ladder named as candidate arena; VOID counted as non-kill; repeatability loss recorded. Ladder recheck at today's pin and repeat probe PENDING.
- 2026-12-26: third pass after an independent review: BAD baseline corrected, one kill definition (runner GREEN), leveler-kill class, repeatability section reworded, section 8 rule restated and the recheck marked as not pre-registered, mn7 recorded as done, section 10 added. Recheck and same-binary repeat probe PENDING.
- 2026-12-26: fourth pass, results in. Ladder recheck FAILED the written rule (45/62/78%, compressed from 27/63/100; descriptive, not pre-registered). Repeat probe: holds on a fast hero (4 of 5 identical), seed 7503 exposed the doorkill bug. Sabotage panel: K1 PASS (25% vs 57%), K2 NOT EXERCISED, K3 PENDING. Trusted descriptively for effects of about 30 points or more.
- 2026-12-26: fifth pass. K3 potion gap NOT SEPARATED and NOT EXERCISED (62% vs 58%, drink rate unchanged); only K1 is a known-bad. leaveTime panel RUNNING, PENDING.
- 2026-12-26: sixth pass. leaveTime panel NOT SEPARATED (60% vs 60%) and INERT in the arena by design; says nothing about leaveTime at the boss. Town-portal failure lines noted as a finding outside the arena question.
- 2026-12-26: seventh pass. Town portal failure counts expanded (1580 lines in 419 arena runs, 81% socket timeout, also on Earned arms); cards TASK-75937, TASK-75939, TASK-75950 named; fix with lane-bot.
- 2026-12-26: eighth pass, CORRECTION. The seventh-pass finding that town portal failures were a real in-run bug (81% socket timeout) is withdrawn: with the portalstep cause tag 77% are terminated-signal at run shutdown and in-run failures are about 0.8 per run, by design per lane-bot. Earned-arm comparison PENDING a fresh arm at a portalstep tree. Struck text kept in the findings section.
- 2026-12-27: ninth pass, CORRECTION. The fourth-pass claim that repeatability holds on a fast hero (probe 4 of 5 identical, tip 4f10016767, parallel 2) is withdrawn: the pre-stated probe at tip e3020cb20a FAILED (2 of 5 lengths, 3 of 5 verdicts, parallel 1 vs 1 and 1 vs 6) and seed 7503 alternates 6:4 between two trajectories on identical start state. Cause unknown (J: a timing race). Seed pairing buys little.
- 2026-12-27: tenth pass. Earned-arm town portal comparison done (6.2 per 100 virtual minutes, zero terminated-signal lines): the arena's shutdown-noise family is the bench-stop path, the portal family is closed. Eighth-pass correction kept above. Sidecar note: mn8 sidecar exited by itself; mn7 sidecars outlived their arms; TASK-75952 open.
