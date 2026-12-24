---
id: TASK-75758
title: >-
  lanesafe: lane-* worktrees are never removed (worktree-prune, merge.sh,
  merge_batch.sh)
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T19:13:00Z'
updated_date: '2026-12-24T19:14:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 69367000
card: "lanesafe"
branch: agent/lanesafe
lane: next
verified: U
owns:
  - "docs/agents/lane-worktrees.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot was removed twice on 2026-12-24 (dailyreport worktree-prune, then the merge queue). Fix is in the ops repo branch agent/lanesafe-ops; this card records it and the rule doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 worktree-prune.py treats lane-* and lanesup as ACTIVE; merge.sh and merge_batch.sh detach instead of removing them (ops repo agent/lanesafe-ops, tests added)
- [ ] #2 Owner activation recipe sent to the coordinator and run
<!-- AC:END -->
