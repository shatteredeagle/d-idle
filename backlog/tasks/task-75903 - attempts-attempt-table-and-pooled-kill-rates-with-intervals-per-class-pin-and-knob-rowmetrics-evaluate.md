---
id: TASK-75903
title: 'attempts: attempt table and pooled kill rates with intervals per class, pin and knob (rowmetrics, evaluate)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T14:55:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69411000
card: "attempts"
no_milestone: "lab redesign stage 1 (docs/research/lab-redesign-2026-12-26.md D.2)"
branch: agent/lab-cards-2026-12-26f
lane: next
verified: U
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
  - "tools/provingground/asserts/evaluate.py"
  - "tools/provingground/asserts/evaluate_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stage 1 card 1 of the lab redesign (owner Q1 yes: pooled attempt-level rates decide boss cards and class readiness). D.2 row attempts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 over the three stored nights (12-23, 12-24, 12-26) rowmetrics reproduces the 2,276 runs and the attempt table of A.2 (boss.jsonl)
- [ ] #2 a night report prints kill per attempt by class, pin and knob with an interval, and marks cells under 8 per side as a read
<!-- AC:END -->
