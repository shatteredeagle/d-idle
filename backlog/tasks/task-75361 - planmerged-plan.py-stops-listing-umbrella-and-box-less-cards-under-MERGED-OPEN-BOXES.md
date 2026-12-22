---
id: TASK-75361
title: 'planmerged: plan.py stops listing umbrella and box-less cards under MERGED, OPEN BOXES'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T14:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69220000
card: "planmerged"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/planmerged
lane: next
verified: U
owns:
  - "tools/backlog/plan.py"
  - "tools/backlog/test_plan.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q1-7 (TASK-75027): prefilled evidence reads as a result and the plan list is noisy.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 plan.py MERGED, OPEN BOXES skips cards with zero boxes, umbrella cards and cards whose only commit is the card itself; test per rule
- [ ] #2 The 21 prefilled skp-* evidence lines are cleared (or the card result names why not)
<!-- AC:END -->
