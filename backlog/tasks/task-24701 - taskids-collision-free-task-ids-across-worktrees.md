---
id: TASK-24701
title: 'taskids: collision-free task ids across worktrees'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T21:35:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 18212000
card: "taskids"
no_milestone: "tooling card, no initiative"
branch: agent/taskids
lane: next
verified: offline
result: "new_task.py reserves ids via taskids.py (worktrees + origin/main + mkdir reservation); check.py --ids-across-worktrees; unit tests offline, not verified live"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/backlog/taskids.py"
  - "tools/backlog/test_taskids.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_new_task.py"
  - "tools/backlog/check.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 new_task.py reserves a free id across worktrees
- [x] #2 check.py --ids-across-worktrees lists shared ids
<!-- AC:END -->
