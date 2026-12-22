---
id: TASK-75450
title: 'econstall: rowmetrics --panel counts paused minutes (a frozen Paused hero is a defect, lab tooling, not CFG)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T21:37:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
dependencies: []
priority: medium
ordinal: 69245000
card: "econstall"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/economystall
lane: next
verify: live
verified: U
result: "rowmetrics --panel paused_min implemented and unit-tested offline; not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "rowmetrics --panel on the SXB6115 log reports paused_min about 2690"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
  - "docs/probes/economystall-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
paused-minutes: rowmetrics --panel prints per arm the count of "paused after too many deaths" lines and the game minutes from that line to the end or the next resume line; test with a log fixture of two arms; owns tools/provingground/rowmetrics.py + its test (lane lab). Not CFG. Why: arm SXB6115 sat Paused for 2690 game minutes unseen by the panel.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis page docs/probes/economystall-2026-12-22.md exists and is true
- [x] #2 rowmetrics --panel (table and --json) adds paused_min and pause count, tested on a fixture of arms (resumed, paused to the end, never paused); output unchanged without a pause
- [x] #3 Lab note on the arm recipe in the probe page (owner decision 2026-12-22)
- [ ] #4 Live check: rowmetrics --panel on the SXB6115 log reports paused_min about 2690 (live check)
<!-- AC:END -->
