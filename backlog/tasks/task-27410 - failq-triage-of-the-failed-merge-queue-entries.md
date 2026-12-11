---
id: TASK-27410
title: 'failq: triage of the failed merge queue entries'
status: Done
assignee:
  - user
created_date: '2026-12-10T15:30:00Z'
updated_date: '2026-12-10T15:30:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 26603000
card: "failq"
no_milestone: "housekeeping"
branch: agent/failq
lane: next
verified: offline
result: "docs/research/failed-queue-triage-2026-12-10.md: verdict per failed queue entry (6 branches, 7 entries): 5 already on main or obsolete, 1 still wanted (pr921, rebase). No entry retried or fixed. Offline."
evidence: "git cherry, git diff origin/main...branch, leakcheck run in the pr921 worktree"
controls: "free: docs only"
owns:
  - "docs/research/failed-queue-triage-2026-12-10.md"
  - "backlog/tasks/task-27410*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator housekeeping: decide for each failed queue entry whether its work is on main by another route, obsolete or still wanted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one verdict row per failed entry with evidence, and the fix for the wanted ones
<!-- AC:END -->
