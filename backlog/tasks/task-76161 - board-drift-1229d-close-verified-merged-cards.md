---
id: TASK-76161
title: 'board-drift-1229d: close verified merged cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T19:21:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69517000
card: "board-drift-1229d"
serves: "infra"
no_milestone: "board maintenance 2026-12-29"
branch: agent/board-drift-1229d
lane: next
verified: offline
result: "DONE: 52 cards closed after a git check of each merge (49 Verify, 3 Done) plus 3 obsolete cards closed; none verified live, no live box ticked (card edits only)"
evidence: "python3 -I tools/backlog/check.py clean; drift.py code D count before 147; per-card merge hashes in each card evidence line"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cards closed only after git check, never as verified live
<!-- AC:END -->
