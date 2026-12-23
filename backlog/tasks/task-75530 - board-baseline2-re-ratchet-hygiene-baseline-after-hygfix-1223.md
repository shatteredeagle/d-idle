---
id: TASK-75530
title: 'board-baseline2: re-ratchet hygiene baseline after hygfix-1223'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T10:09:00Z'
updated_date: '2026-12-23T10:33:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69291000
card: "board-baseline2"
no_milestone: "board hygiene upkeep"
branch: agent/board-baseline2
lane: next
verified: U
owns:
  - "tools/backlog/hygiene-baseline.json"
exclusive: []
contracts: []
result: 'baseline re-ratcheted: in_progress_idle 3 to 2, every other metric equal (dead_dependency 30, verify_all_ticked 99); merged, board-only, nothing live'
evidence: 'hygiene.py --check-baseline ok before write; --write-baseline diff is one line'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Weekly ratchet (docs/process/backlog-hygiene.md). Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 baseline written with --write-baseline, no metric above the committed value
<!-- AC:END -->
