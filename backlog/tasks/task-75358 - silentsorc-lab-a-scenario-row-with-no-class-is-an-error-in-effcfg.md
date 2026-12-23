---
id: TASK-75358
title: 'silentsorc-lab: a scenario row with no class is an error in effcfg'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T13:57:00Z'
updated_date: '2026-12-22T23:16:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69217000
card: "silentsorcl"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/silentsorc-lab
lane: next
verified: U
owns:
  - "internal/effcfg/effcfg.go"
  - "internal/effcfg/effcfg_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. effcfg scenario mode takes the row's first matrix class when none is given, errors naming the row when it has none; app config hash unchanged (39f8bed6fe65)."
evidence: "go test -p 1 ./internal/effcfg ./cmd/d2scenario; go run ./cmd/effcfg --app --check; every shipped row lists a matrix class (TestEveryScenarioRowHasClass)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3, lab half (internal/effcfg/effcfg.go:175).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/effcfg/effcfg.go returns an error naming the row when a scenario row resolves no class instead of Sorceress; test with two classes
- [x] #2 go run ./cmd/effcfg --app --check and every row of the scenario table still resolve
<!-- AC:END -->
