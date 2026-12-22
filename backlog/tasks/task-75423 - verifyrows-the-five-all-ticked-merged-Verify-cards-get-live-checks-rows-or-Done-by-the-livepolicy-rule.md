---
id: TASK-75423
title: 'verifyrows: the five all-ticked merged Verify cards get live-checks rows or Done by the livepolicy rule'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T18:42:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69232000
card: "verifyrows"
no_milestone: "coordinator ready list 2026-12-22 (hygiene sweeps)"
branch: agent/verifyrows
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "hygiene.py verify_all_ticked is at most 99 on main after merge"
owns:
  - "backlog/tasks/"
  - "docs/live-checks.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TASK-75347, 75350, 75365, 75367 and 75384 each get a docs/live-checks.md row (if a play change, per hygexempt/livepolicy) or move to Done by the rule in TASK-75325; each decision justified in result
- [ ] #2 Live check: hygiene.py verify_all_ticked is at most 99 on main after merge (live check)
<!-- AC:END -->
