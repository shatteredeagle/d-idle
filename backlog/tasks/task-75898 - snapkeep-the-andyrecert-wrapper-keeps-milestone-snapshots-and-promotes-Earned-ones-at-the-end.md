---
id: TASK-75898
title: 'snapkeep: the andyrecert wrapper keeps milestone snapshots and promotes Earned ones at the end'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T14:52:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69407000
card: "snapkeep"
no_milestone: "lab redesign stage 1"
branch: agent/lab-cards-2026-12-26f
lane: next
verified: U
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row snapkeep, C.2 step 6; today the wrapper deletes the snapshots when the arm ends so Earned saves are lost (6807 lost).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 andyrecert.sh stops deleting snaps at arm end (andyrecert.sh:194), keeps them in a pool and runs d2splits promote -ledger for Earned arms, GREEN or RED, up to five saves per hero
- [ ] #2 after one night the hero corpus holds an Earned save for every class and milestone an arm reached; test covers a stopped (not judged) arm refused as Earned
<!-- AC:END -->
