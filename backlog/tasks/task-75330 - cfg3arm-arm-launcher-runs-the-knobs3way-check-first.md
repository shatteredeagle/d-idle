---
id: TASK-75330
title: 'cfg3arm: arm launcher runs the knobs3way check first'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T20:17:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies:
  - TASK-75329
priority: medium
ordinal: 69199000
card: "cfg3arm"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/board-1221j
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next 3 Proving Ground arm starts print the knobs3way check result before the run, and a bad arm does not start"
owns:
  - "tools/provingground/run.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Sibling of cfg3wire, split per lane: the lab arm launcher must run the 3-way knob check before an arm starts so an arm cannot carry an undeclared knob into a run. Confirm the launcher file (run.sh is the wrapper today) before editing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/provingground/run.sh calls tools/provingground/knobs3way.sh check before an arm starts and aborts on exit 1 (not in -dry-run)
- [ ] #2 Test or dry-run proof that a seeded bad arm stops the start
- [ ] #3 Live check: the next 3 Proving Ground arm starts print the knobs3way check result before the run, and a bad arm does not start (live check)
<!-- AC:END -->
