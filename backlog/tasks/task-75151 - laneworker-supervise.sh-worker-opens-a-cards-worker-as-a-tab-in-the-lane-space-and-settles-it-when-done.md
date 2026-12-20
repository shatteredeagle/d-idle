---
id: TASK-75151
title: 'laneworker: supervise.sh worker opens a card''s worker as a tab in the lane space and settles it when done'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T19:07:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies:
  - TASK-75150
priority: high
ordinal: 69075000
card: "laneworker"
branch: agent/board-1219f
lane: later
verified: U
result: "filed, not started; nothing verified live"
partial: true
partial_reason: "filed by the board batch; the work happens on its own branch"
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: workers briefed per card are invisible in the app today; the sidebar can only show them if they are tabs of the lane space. Done when a worker for one card shows as a tab with its state and folds away when finished. Depends on lanetag (same file, one branch at a time). The sidebar row drawing is a separate repo and not in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 supervise.sh worker <lane> <card> opens a tab named <card> in the lane's space with the card's worktree as folder (app tab.new), refuses past 3 open workers per lane, and has --dry-run
- [ ] #2 supervise.sh worker-done <lane> <card> settles the tab (app tab.settle); the tab keeps running
- [ ] #3 supervise_test.sh covers open, cap, done and dry-run with a stub app binary
- [ ] #4 one live check with a throwaway session on a hidden test space shows the tab nested under the lane row and settled afterwards; result says verified live or not
<!-- AC:END -->
