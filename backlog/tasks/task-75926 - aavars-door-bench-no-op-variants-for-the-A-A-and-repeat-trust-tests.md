---
id: TASK-75926
title: 'aavars: door-bench no-op variants for the A/A and repeat trust tests'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T18:45:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "aavars"
no_milestone: "lab trust tests 2026-12-26"
branch: agent/aavars
lane: next
verified: U
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
  - "internal/scenario/doorbench.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
No-op controls for the owner's A/A and repeat trust tests.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 noop-a and noop-b in variants.json
- [x] #2 doorbench_test.sh covers plan and apply
<!-- AC:END -->
