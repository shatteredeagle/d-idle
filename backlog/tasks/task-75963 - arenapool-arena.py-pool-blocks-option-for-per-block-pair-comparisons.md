---
id: TASK-75963
title: 'arenapool: arena.py --pool-blocks option for per-block-pair comparisons'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T14:36:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69437000
card: "arenapool"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-27a
lane: next
verified: U
partial: true
partial_reason: "card only, code not started"
result: "not started: card only"
owns:
  - "tools/provingground/arena.py"
  - "tools/provingground/arena_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-27 by lane-lab while reading the trust set: arena.py pools every @slotN block of a variant into one arm, so a control-vs-repeat comparison (blocks baseline+slot2 vs slot3+slot4 of the same variant) had to be pooled by hand. p3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 arena.py compare accepts --pool-blocks A=baseline,slot2 B=slot3,slot4 (blocks of one variant) and prints the per-pair difference, Fisher p and verdict
- [ ] #2 arena_test.py covers it with a fixture
<!-- AC:END -->
