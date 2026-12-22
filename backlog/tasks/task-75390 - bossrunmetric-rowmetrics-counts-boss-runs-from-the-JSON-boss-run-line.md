---
id: TASK-75390
title: 'bossrunmetric: rowmetrics counts boss runs from the JSON boss run line'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T17:01:00Z'
updated_date: '2026-12-22T17:42:00Z'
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
verified: offline
result: merged offline; panel counts boss runs, kills, stage-retreats per boss from the JSON boss run line and flags observer mismatch; live panel check open
live_check: "next group's panel shows non-zero boss runs matching the bot log (lane-lab)"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/provingground/rowmetrics_test.py (9 ok); bash tools/provingground/rowmetrics_test.sh; real night-2026-12-18-L SXNB2862 arm: Andariel 22/1/12"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the panel matched boss runs with a text pattern, so lane-lab reported no boss run for arms with 22 and 32 runs. Done when: `rowmetrics.py --panel` counts the JSON `"msg":"boss run"` lines per boss (runs, killed, stage-retreat phases) and compares them with the observer kill lines. Real arm check (offline): 22 Andariel runs, 1 kill, 12 retreats.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rowmetrics --panel and --json report boss_runs, boss_runs_killed, boss_stage_retreats per boss from the JSON boss run line, plus observer kills with a mismatch flag
- [x] #2 fixture tests cover a zero-run Sorceress arm and a 22-run Necromancer-like arm
- [ ] #3 Live check: next group's panel shows non-zero boss runs matching the bot log (lane-lab) (live check)
<!-- AC:END -->
