---
id: TASK-75085
title: 'boardsweep: close board cards whose work is merged and boxes are true'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T20:40:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 69028000
card: "boardsweep"
branch: agent/boardsweep
lane: now
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Housekeeping, owner go 2026-12-18 (item 5). plan.py lists 48 'MERGED, OPEN BOXES' cards and several cards whose work is on main but read Proposed/To Do/In Progress. Close what is provably done and list the rest; never touch a card whose status is Queued or In Progress with an open branch (git branch -r / worktree list), never tick a box that is not true, never edit docs/BACKLOG.md, CHANGELOG, INDEX, OWNERS or STATUS.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 closed cards listed with evidence, uncertain ones listed for the owner
<!-- AC:END -->
