---
id: TASK-76118
title: 'mergeqwait: mergeq.sh wait <branch|id> blocks until merged or failed'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69497000
card: "mergeqwait"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): lane leads depend on the coordinator relaying 'X merged, rebase now'; about ten such relays happened today. Fix: mergeq.sh wait <branch|id> [--timeout S] blocks until the entry is merged or failed, prints the result (merge commit or failing step) and exits 0 or 1, so leads can chain their own rebase. Done proves: a lane lead rebases after a dependency merges without any coordinator message. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 mergeq.sh wait <branch|id> [--timeout S] prints result and exits 0 merged, 1 failed, 2 timeout, with tests (ops repo)
- [ ] #2 docs/merging.md documents wait and the lane briefs point to it
<!-- AC:END -->
