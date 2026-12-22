---
id: TASK-75354
title: 'stopread: lab arm groups stop at the decision read, one sentinel arm runs to the cap'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:56:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69213000
card: "stopread"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/stopread
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "one lightning group stops its arms at game minute 600 and the sentinel arm runs on; the card result quotes the arm-hours saved"
owns:
  - "tools/provingground/stopread.sh"
  - "tools/provingground/stopread_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Process review R1 recommendation 3 (about 70 of 92 arm-hours per day were cap-run or invalid, E4). The lab lead answers on this card whether read 1 at minute 600 is the decision point before the live box is run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A script reads results.json of an arm at game minute 600, writes read 1 (life lost per kill, potions bought per vh, boss decisions) to the card or RUN.txt, and stops arms that are paused, stalled or have zero boss decisions
- [ ] #2 One sentinel arm per group is exempt and runs to the cap
- [ ] #3 A group start checklist (required knobs present, pin contains every fix the group tests, no open fix for the loop the last group died in) is printed by the same script; offline test with a fake results.json for each case
- [ ] #4 Live check: one lightning group stops its arms at game minute 600 and the sentinel arm runs on; the card result quotes the arm-hours saved (live check)
<!-- AC:END -->
