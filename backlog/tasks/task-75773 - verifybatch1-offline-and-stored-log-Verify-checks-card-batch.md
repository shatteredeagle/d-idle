---
id: TASK-75773
title: 'verifybatch1: offline and stored-log Verify checks, card batch'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T00:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69375000
card: "verifybatch1"
no_milestone: "ops Verify backlog sweep"
branch: agent/verifybatch1
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "each Done card carries a verified: line naming command or log line and tip"
started: 2026-12-24
owns:
  - "backlog/tasks/"
  - "tools/uishots/fightcheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: drift F, Verify cards older than 14 days. Done when: cheap wins first (5600, 536, 1960, 320, 17300), no card Done without verified: line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The 10 offline-checkable and 38 stored-log Verify cards from ~/.cache/tick/verify-plan-2026-12-25.md are checked; passing ones get a verified: line, failing or doubtful ones stay Verify with a note
- [ ] #2 tools/uishots/fightcheck.py stale regex fixed (TASK-17300)
- [ ] #3 Live check: each Done card carries a verified: line naming command or log line and tip (live check)
<!-- AC:END -->
