---
id: TASK-75845
title: 'logreadB: close Verify cards from stored Earned arm logs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T21:56:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 69385000
card: "logreadB"
no_milestone: "board hygiene"
branch: agent/logreadB
lane: next
verified: offline
result: "board hygiene only: TASK-75215, 75462, 75460, 75738, 75390 closed on stored Earned arms (night-2026-12-24-AF SXN26709 pin cae250f5c8, writes after start 0); TASK-75802, 75803, 75394, 67605, 75450, 75247 left in Verify with a gap note; no code, no runs"
evidence: "zstd -dc reads of ~/.cache/andyrecert arms; git merge-base --is-ancestor per merge commit; tools/preflight-local.sh"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: test-scope plan 7 and owner decision 2026-12-25 (mechanism assert on an Earned arm closes default-on cards). Done when: each card is closed with arm evidence or carries a one-line gap.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 five Verify cards closed on a stored Earned arm (75215 75462 75460 75738 75390) and six left with a one-line gap note
<!-- AC:END -->
