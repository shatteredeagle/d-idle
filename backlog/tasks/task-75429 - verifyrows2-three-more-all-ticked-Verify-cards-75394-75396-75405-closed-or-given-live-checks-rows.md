---
id: TASK-75429
title: 'verifyrows2: three more all-ticked Verify cards (75394, 75396, 75405) closed or given live-checks rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T19:45:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69239000
card: "verifyrows2"
no_milestone: "coordinator refill 2026-12-22, baseline prep"
branch: agent/verifyrows2
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "hygiene.py verify_all_ticked is at most 99 on main after merge"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TASK-75394, 75396 and 75405 are each Done (evidence/doc cards, rule of TASK-75325 and 75368) or carry a live-checks row, each justified in result; TASK-75394 is partial with 11 open proof cards: decide whether partial cards leave Verify
- [ ] #2 Live check: hygiene.py verify_all_ticked is at most 99 on main after merge (live check)
<!-- AC:END -->
