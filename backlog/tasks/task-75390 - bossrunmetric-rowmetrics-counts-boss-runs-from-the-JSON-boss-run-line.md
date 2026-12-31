---
id: TASK-75390
title: 'bossrunmetric: rowmetrics counts boss runs from the JSON boss run line'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T17:01:00Z'
updated_date: '2026-12-25T21:30:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69230000
card: "bossrunmetric"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/bossrunmetric
lane: next
verify: live
verified: live
result: "verified in a stored Earned arm (owner decision 2026-12-25, mechanism assert): panel boss runs match the bot log in an Earned arm: rowmetrics --panel on SXN26709 (night-2026-12-24-AF, Necromancer, pin cae250f5c8, ledger run_label Earned, writes_after_start 0) prints Andariel 9/1/4 obs=1, Blood Raven 9/1/0 obs=1, The Countess 2/1/0 obs=1, The Smith 4/0/0 obs=0, no MISMATCH; hand grep of the JSON 'boss run' lines gives the same 9/9/2/4 runs (24 total) and the same killed and observer-kill counts. Earlier result: merged offline; panel counts boss runs, kills, stage-retreats per boss from the JSON boss run line and flags observer mismatch; live panel check open"
live_check: "next group's panel shows non-zero boss runs matching the bot log (lane-lab)"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/provingground/rowmetrics.py --panel ~/.cache/andyrecert/night-2026-12-24-AF/SXN26709 vs zstd -dc | grep '\"msg\":\"boss run\"' per boss; git merge-base --is-ancestor 28a3cf8b52 cae250f5c8 yes"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the panel matched boss runs with a text pattern, so lane-lab reported no boss run for arms with 22 and 32 runs. Done when: `rowmetrics.py --panel` counts the JSON `"msg":"boss run"` lines per boss (runs, killed, stage-retreat phases) and compares them with the observer kill lines. Real arm check (offline): 22 Andariel runs, 1 kill, 12 retreats.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rowmetrics --panel and --json report boss_runs, boss_runs_killed, boss_stage_retreats per boss from the JSON boss run line, plus observer kills with a mismatch flag
- [x] #2 fixture tests cover a zero-run Sorceress arm and a 22-run Necromancer-like arm
- [x] #3 Live check: next group's panel shows non-zero boss runs matching the bot log (lane-lab) (live check)
<!-- AC:END -->
