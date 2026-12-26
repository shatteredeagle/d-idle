---
id: TASK-75903
title: >-
  attempts: attempt table and pooled kill rates with intervals per class, pin
  and knob (rowmetrics, evaluate)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T14:55:00Z'
updated_date: '2026-12-26T16:36:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69411000
card: "attempts"
no_milestone: "lab redesign stage 1 (docs/research/lab-redesign-2026-12-26.md D.2)"
branch: agent/attempts
lane: next
verified: U
result: "merged, not verified live (offline tool). `python3 -I tools/provingground/rowmetrics.py --attempts <night folders>` over the nights 12-24 AD, 12-24 AF, 12-26 RN1: 65 arms (same class split as A.2), 2,302 Andariel runs vs 2,276 in A.2 (+26: four RN1 arms were still running at the A.2 read; per-arm counts equal on all other arms), 37 arms with a kill (boss.jsonl of A.2 also holds 37). Per cell: kill per run with a Wilson interval by class, pin, knob, class x pin; cells with fewer than 8 arms carry read. The 12-23 nights hold 64 arms and 1,744 runs more."
evidence: "python3 -I tools/provingground/rowmetrics_test.py (30 ok); rowmetrics.py --attempts on ~/.cache/andyrecert night-2026-12-24-AD, -AF, night-2026-12-26-RN1"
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
- [x] #1 over the three stored nights (12-23, 12-24, 12-26) rowmetrics reproduces the 2,276 runs and the attempt table of A.2 (boss.jsonl)
- [x] #2 a night report prints kill per attempt by class, pin and knob with an interval, and marks cells under 8 per side as a read
<!-- AC:END -->
