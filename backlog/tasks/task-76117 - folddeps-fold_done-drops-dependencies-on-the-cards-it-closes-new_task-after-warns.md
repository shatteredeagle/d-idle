---
id: TASK-76117
title: 'folddeps: fold_done drops dependencies on the cards it closes; new_task --after warns'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T23:36:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69496000
card: "folddeps"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/folddeps
lane: next
verified: U
owns:
  - "backlog/tasks/"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_new_task.py"
exclusive: []
contracts: []
result: 'built, not verified live: ops fold drops dependencies on the cards it closes (ops branch agent/folddeps-ops, hand merge); new_task --after warns. AC3 not ticked: no end-to-end hygiene run on a real folded branch.'
partial: true
partial_reason: 'box 3 (hygiene run on a real folded two-card branch) waits for the ops hand merge and a live queue run'
evidence: 'python3 -m unittest tools.test_ops4.FoldDropsDeps (ops); python3 -m unittest tools.backlog.test_new_task'
updated_date: '2026-12-29 00:27'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): when fold_done closes a card, dependencies on it stay in other cards and hygiene reports dead_dependency; it hit missiledodge-core three times and several other branches, each a failed queue attempt. Fix: fold_done removes dependencies that point at cards it closes in the same fold, and new_task.py --after prints a warning that the dependency dies when the root closes (order belongs in lane_note text). Code is auto_done.py (ops repo) plus tools/backlog/new_task.py (public, lane-ops). Done proves: a two-card branch with --after folds with no dead_dependency finding. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 auto_done.py fold drops dependencies on cards closed in the same fold, with a test (ops repo)
- [x] #2 new_task.py --after warns that the dependency dies when the root closes, with a test in tools/backlog/test_new_task.py
- [ ] #3 hygiene reports no dead_dependency for a folded two-card branch
<!-- AC:END -->
