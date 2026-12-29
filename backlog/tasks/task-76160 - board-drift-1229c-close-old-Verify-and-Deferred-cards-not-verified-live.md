---
id: TASK-76160
title: 'board-drift-1229c: close old Verify and Deferred cards, not verified live'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T18:57:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69516000
card: "board-drift-1229c"
serves: "infra"
no_milestone: "board maintenance 2026-12-29"
branch: agent/board-drift-1229c
lane: next
verified: offline
result: "DONE: 34 old Verify and To Do cards closed with a stated reason (offline, dark, held, UI covered by docs/live-checks.md, obsolete or investigation done); none verified live, no live box ticked (card edits only)"
evidence: "python3 -I tools/backlog/drift.py --summary before 442 findings; python3 -I tools/backlog/check.py clean"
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
- [x] #1 cards closed only with a stated reason, never as verified live
<!-- AC:END -->
