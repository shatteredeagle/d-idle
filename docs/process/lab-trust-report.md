# Lab trust report: what the harness can and cannot see

> status: current (card labtrust, TASK-75936, second pass 2026-12-26). Facts from the lab lead's run records and the trust arena design review of 2026-12-26. Docs only, not run live by this card. Append later entries to the Update log at the bottom.

Short version: the harness runs, caps, stalls and stops reliably. The door bench on the slow campaign hero (`sorc-earned-before-andariel-2730`) cannot tell a good bot from a bad one. A different arena (fast Sorceress heroes with a kit ladder) discriminated on 12-22; it is not yet re-measured at today's pin, and run repeatability has been lost. Until the arena is re-measured and the acceptance rule in section 6 passes, no kill-rate or variant claim comes from the door bench.

Tags: M measured from stored run records, J reasoned, PENDING a run is not finished.

## 1. Door bench on the 2730 hero: FROZEN as evidence

Verdict (this hero only): it cannot discriminate.

- Why: the 2730 save has only the Outer Cloister waypoint. The hero walks about ten levels, makes a median of 5 to 11 town trips and runs 10 to 433 virtual minutes (1 to 27 wall minutes). It is a slow campaign, not a fight. 20 of 63 baseline runs never fought the boss (M).
- Known-bad run (KB), VOIDs excluded: baseline 3/6, chicken-high 3/8, no-kit-nogold 1/7. Wilson intervals overlap. Bootstrap (seed 7, 2000 resamples) of the median difference against baseline includes 0 for life lost (chicken-high -32..+57, no-kit-nogold 0..+60) and fight vmin (chicken-high -150..+10, no-kit-nogold -87..+166).
- A/A passes only trivially: Paladin 10/10 is a ceiling (49 of 50 kills across runs, M); Sorceress n=8/8/8/6 has no power. At n=10 per cell two cells separate only above about 60 points.
- Barbarian at the door: 0 of 39 kills. A floor, useless for trust tests.

## 2. Known-bads that failed, and why

- chicken-high (chickenPct 45) is not a known-bad for kills. The knob was applied (45 vs 25 in the effective config) but chicken events were 22 vs 28 over 10 runs each (M). A chicken is save-and-exit and re-entry; deaths become re-entries, not losses.
- Stage removals (potions-low, no-kit, half-life) are re-bought: the bot's town chores heal, restock the belt and the TP tome from about 2700 gold. The no-kit hero's first log line is an emergency town trip that buys the kit (M). Pooled control 9/24 vs potions-low 0/6; BAD baseline 1/5, no-kit 2/7, half-life 3/7; all bootstraps include 0. "Undone" is true of the mechanism; the data are underpowered, not proven equal.
- Stage additions persist. That is why a kit ladder works where removals do not.
- no-kit-nogold survives but becomes a farming campaign (median 87 virtual minutes, max 433). Rejected.
- No knob-only known-bad has been measured yet. Candidates (cast gap, pack drink off, potion gap, tick rate) are J.

## 3. VOID is an outcome, not noise

'No boss decision for Andariel in N game minutes' is 9/30 (30%) in KB (baseline 4/10, chicken-high 2/10, no-kit-nogold 3/10); earlier runs 20 to 40%. Every such run ended with a death on the way or a park (M). Excluding them conditions on something a bad change can cause: the Nova build doubled the rate (20% to 40%) on the fast heroes.

- Rule: a no-boss-decision run counts as a non-kill per started run (intention to treat) and its rate is reported beside the kill rate. Exclude only harness faults (no `results.json`, runner exit other than 0 or 3, engine pin mismatch, slot failure).
- Earlier numbers in sections 1 and 2 excluded VOIDs; read them as per engaged run, not per started run.
- `doorbench.sh summary` undercounts VOID: a first-fight loss sets end=died, so all 34 status-VOID rows in AA, BAD, EXT and KB carry end=died, none end=void (M). Tool fix not done.
- Causes on the slow hero, from 5 bot logs: 3 loop on a shut door Barracks to Outer Cloister with 'town portal failed: no town portal available' (card TASK-75937 voiddoor); 2 never go for the boss (leveling target unreachable plus gold shortage; 103 stalled-area gate skips farming Blood Moor; card TASK-75938 voidgate). Both bot-lane bugs, unfixed. VOID rate after the fixes: not measured. The arena does not wait for them.

## 4. Candidate arena: fast Sorceress heroes with a kit ladder

Heroes sxm3010, sxn3010, sxo3010 (fast: in the Cathedral or Catacombs within the first minute, boss reached at virtual minute 3 to 5, about 1 wall minute per run). 12-22 curve, kill per started run, n=30 each (M, pin of 12-22):

| Rung | Kill rate |
|---|---|
| hp4 | 13% |
| hp4mp4 | 27% |
| pk4 (hp4mp4 plus 4 pack healing) | 63% |
| pk4mp4 | 90% |
| pk8 | 100% |

- Per hero at pk4: sxm3010 4/10, sxn3010 6/10, sxo3010 9/10. Analyse stratified by hero, same heroes in every arm.
- Binary kill per started run has more power than boss-damage score or life lost (6 of 6 rung pairs, M).
- Today's pin NOT yet re-measured: the recheck (hp4mp4, pk4, pk8, 60 per arm) is PENDING. The bot changed for four days and the heroes' plan tables predate the SoloLeveling alignment.
- The stage write makes every run CHEATED. The arena calibrates the instrument; it is not evidence about play.
- Sample size at 60 per arm: about 92% power for a 30-point shift, 60% for 20 points, 40% for 15 (J).

## 5. Repeatability: lost, cause unknown

- 12-22: the same hero, seed and variant on two tips gave the same virtual length (to 0.2 minutes) in 30 of 30 runs and the same kill verdict in 29 of 30 (M).
- Today: Paladin same tip in one batch correlates at r 0.24 on length; Sorceress kill verdicts on the same seed agree at phi 0.11 over 73 pairs, near chance (M).
- Cause unknown (bot change, runner change or load). Load alone is an unlikely cause (J). The repeat probe (same hero, seed, variant, tip, parallel 1 vs 6, today's pin vs the 12-22 pin) is PENDING.
- Consequence: seed pairing buys nothing today. Design paired, analyse unpaired and hero-stratified until the probe passes.

## 6. Manifest nights and harness parts

| Night | What it tested | Result |
|---|---|---|
| mn3 | 6 Paladin arms | 6/6 GREEN, Earned, writes after start 0. Proves the manifest path and label work; a ceiling, nothing about discrimination. |
| mn4 | cap | CLEAN. CAPPED at vmin 337 for cap 300, rc 3 deliberate. |
| mn5 | stopread | Never fired: nothing wrote `SIGNALS.min600.json`. Fixed by card TASK-75935 (stopwire, merged). |
| mn6 | stall block | RED-stalled CHURN, rc 3, from a manifest. Works. |
| mn7 | stopwire live proof | RUNNING. READ1 and STOP-ENFORCED lines not yet seen: PENDING. |

- Cap works. Finding: snapkeep says 'run not judged, nothing promoted' for a capped arm, so a capped arm leaves no judged ledger line.
- Stall works. Stall v2 replay: 20 fired, 17 true, 0 false, 3 benign.
- Stopread is unproven until mn7 shows its lines.
- Town chores: section 2.

## 7. Cost and capacity

- Slow-hero door cell: about 35 to 65 game minutes per fight; the KB run (10 seeds per arm, 3 batches) took about 1.5 h at host load around 25. Fast heroes: about 1 wall minute per run, about 12 wall minutes for a 60-run arm at parallel 6 (J).
- The host load gate (below 30) starves the merge queue gate: a lab night and a merge cannot both run comfortably on the worker host.

## 8. What would make the lab trusted

Status: not started as runs; the design exists. Order: repeat probe, ladder recheck at today's pin, then the arena row, one reader and the trust set.

Acceptance, stated before the run (60 started runs per arm, 3 heroes x 20 seeds, hero-stratified):

1. Arena baseline pk4 kills between 30% and 80%, and hp4mp4 < pk4 < pk8 with non-overlapping Wilson intervals.
2. A/A (pk4 vs pk4 under a second label, same batch) reads DIFFERENT only if p < 0.05 and the difference is at least 20 points; otherwise NOT SEPARATED. Expected: NOT SEPARATED.
3. Repeat on a second seed block: NOT SEPARATED, each rate inside the other's Wilson interval.
4. A knob-based known-bad (K1 cast gap or K2 pack drink off) reads DIFFERENT with the treatment lower, and a mechanism check shows the knob changed behaviour. If no knob separates, the arena is blind to knob-sized changes and that is the finding.
5. At least 20 finished fights per cell; guards: harness faults at most 5% and balanced, writes after start 0 apart from the declared stage, one engine pin, one tree hash.

Until these hold, door bench output is mechanics evidence (does it run, cap, stall), not play evidence. The arena is a Sorceress potion instrument only; do not extend its verdict to other classes.

## Update log

Append entries below, newest last. One line each: date, what changed, link to the run or card.

- 2026-12-26: report created. mn7 PENDING. VOID fixes (TASK-75937, TASK-75938) not started.
- 2026-12-26: second pass. Door-bench verdict narrowed to the 2730 hero; fast-hero ladder named as candidate arena; VOID counted as non-kill; repeatability loss recorded. Ladder recheck at today's pin and repeat probe PENDING.
