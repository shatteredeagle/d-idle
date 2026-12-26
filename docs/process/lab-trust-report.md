# Lab trust report: what the harness can and cannot see

> status: current (card labtrust, TASK-75936, 2026-12-26). Facts from the lab lead's run records of 2026-12-26. Docs only, not run live by this card. Append later entries to the Update log at the bottom.

Short version: the lab harness runs, caps, stalls and stops reliably. The door bench cannot tell a good bot from a bad one. Until it can, no kill-rate or variant claim comes from it.

## 1. Door bench (`tools/provingground/doorbench.*`): FROZEN as evidence

Verdict: the door bench cannot discriminate. No kill-rate or variant claim from it until a known-bad variant separates from baseline.

Known-bad discrimination run (KB), Sorceress key `sorc-earned-before-andariel-2730`, VOID cells excluded:

| Arm | Kills / finished fights |
|---|---|
| baseline | 3/6 |
| chicken-high (known-bad, chickenPct 45) | 3/8 |
| no-kit-nogold | 1/7 |

- Wilson intervals overlap for all three arms.
- Bootstrap of the median difference against baseline (seed 7, 2000 resamples) includes 0 in every case:
  - life lost: chicken-high -32..+57, no-kit-nogold 0..+60;
  - fight vmin: chicken-high -150..+10, no-kit-nogold -87..+166.
- A variant we know is bad (chickenPct 45) did not separate. The bench has no power at these sizes.

Earlier results, same verdict:

- A/A passes only trivially. Paladin 10/10 is a ceiling (everything wins). Sorceress n=8/8/8/6 has no power to see a difference.
- Stage variants (potions-low, no-kit, half-life) are neutralised by the bot's town chores. The fight starts in town, so the bot heals, restocks the belt and the TP tome from about 2700 gold before the fight. Pooled control 9/24 against potions-low 0/6; BAD baseline 1/5, no-kit 2/7, half-life 3/7. Every bootstrap includes 0.

What this means: a variant that degrades the starting kit is undone before the fight. A knob that acts inside the fight (chickenPct) is not undone but the bench still cannot see it at n of 6 to 8.

## 2. VOID cells: 'no boss decision for Andariel in N game minutes'

Status: cause found, both causes are bot bugs, neither fixed.

- Rate: 9/30 (30%) in KB (baseline 4/10, chicken-high 2/10, no-kit-nogold 3/10). Earlier runs 20 to 40% (A/A cells 2/10 to 4/10).
- Cause, from 5 bot logs:
  - 3 of 5 loop on a shut door Barracks to Outer Cloister with 'town portal failed: no town portal available'. Card TASK-75937 (voiddoor).
  - 2 of 5 never go for the boss: the leveling target is unreachable plus a gold shortage, and the stalled-area gate skips farming Blood Moor 103 times. Card TASK-75938 (voidgate).
- VOID rate after the fixes: not measured.
- Effect on trust: a third of the cells produce no fight. Excluding them is correct but costs a third of the compute and could hide a bias if VOID correlates with the variant (not checked).

## 3. Manifest nights

| Night | What it tested | Result |
|---|---|---|
| mn3 | 6 arms, Sorceress | 6/6 GREEN, Earned, writes after start 0. Cap and stopread were not reached. |
| mn4 | cap | CLEAN. CAPPED at vmin 337 for cap 300, rc 3 (deliberate). |
| mn5 | stopread | Did not fire: nothing wrote `SIGNALS.min600.json`. Finding, fixed by card TASK-75935 (stopwire, merged). |
| mn6 | stall block | RED-stalled CHURN, rc 3, from a manifest. Works. |
| mn7 | stopwire live proof | RUNNING. READ1 and STOP-ENFORCED lines not yet seen: PENDING. |

- Cap: works. Finding: snapkeep reports 'run not judged, nothing promoted' for a capped arm, so a capped arm leaves no judged ledger line. A capped arm is invisible in the ledger.
- Stall: works from a manifest. Stall v2 replay: 20 fired, 17 true, 0 false, 3 benign.
- Stopread: broken until stopwire; wired now but not yet proven live (mn7 pending). Until the READ1 and STOP-ENFORCED lines show, treat stopread as unproven.
- Town chores: see section 1. They are the reason the stage variants do nothing.

## 4. Cost and capacity

- A door cell takes about 35 to 65 game minutes per fight.
- The KB run (10 seeds per arm, 3 batches) finished in about 1.5 h at host load around 25.
- The host load gate (below 30) also starves the merge queue gate: a lab night and a merge cannot both run comfortably on the worker host.
- At about 30% VOID, 20 finished fights per cell needs about 29 launched cells per arm.

## 5. What would make the lab trusted

Status: not started. The lab lead is picking the arena.

Needed:

1. A trust arena that does not saturate (no 10/10 ceiling) and is not undone by town chores.
2. Kill rate near 50% at baseline, where a change in either direction shows.
3. A knob-based known-bad (chickenPct style), not a stage variant.
4. At least 20 finished fights per cell (VOID excluded).
5. A/A, a repeat of the baseline, and the known-bad, in the same night.
6. A rule stated before the run: the lab discriminates when the known-bad separates by Wilson non-overlap OR a bootstrap median difference that excludes 0 in the harmful direction.

Until all six hold, doorbench output is mechanics evidence (does it run, does it cap, does it stall), not play evidence.

## Update log

Append entries below, newest last. One line each: date, what changed, link to the run or card.

- 2026-12-26: report created. mn7 PENDING. VOID fixes (TASK-75937, TASK-75938) not started. Trust arena not started.
