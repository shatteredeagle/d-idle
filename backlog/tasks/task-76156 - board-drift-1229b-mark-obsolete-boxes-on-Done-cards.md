---
id: TASK-76156
title: 'board-drift-1229b: mark obsolete boxes on Done cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T17:29:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69514000
card: "board-drift-1229b"
serves: "infra"
no_milestone: "board maintenance 2026-12-29"
branch: agent/board-drift-1229b
lane: next
verified: offline
result: "DONE: 55 Done cards had their non-live unticked boxes marked obsolete (ticked with an (obsolete: reason) suffix) where the card result or partial_reason says obsolete, superseded or dropped; the rest listed in the remaining file (not verified live, card edits only)"
evidence: "python3 -I tools/backlog/drift.py before 213 B cards, after see report; python3 -I tools/backlog/check.py clean"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Drift class B: boxes marked obsolete only where the card itself says so (owner decision 2026-12-29).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boxes marked obsolete only where the card says so
<!-- AC:END -->
