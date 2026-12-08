---
id: TASK-19903
title: 'labelpredict: predict the best run label of each scenario row offline'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T15:16:00Z'
labels:
  - bot
  - feature
milestone: m-14
dependencies: []
priority: medium
ordinal: 18203000
card: "labelpredict"
branch: agent/labelpredict
lane: next
verified: U
result: "d2scenario validate prints, per row that declares expect_label, the best label (same RunLabelOf) and what blocks the next tier; runtime facts listed as needs runtime; validate fails when expect_label exceeds it. Declared on official and fresh-andariel rows. Offline only, not verified live."
owns:
  - "internal/scenario/predict.go"
  - "cmd/d2scenario/validate.go"
  - "cmd/d2scenario/validate_test.go"
  - "internal/scenario/scenario.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/official.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 validate prints the best reachable label and its blocker per declared row
- [x] #2 validate fails when expect_label exceeds the reachable label; two-class test
<!-- AC:END -->
