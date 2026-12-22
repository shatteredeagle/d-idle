---
id: TASK-75358
title: 'silentsorc-lab: a scenario row with no class is an error in effcfg'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:57:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69217000
card: "silentsorcl"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/silentsorcl
lane: next
verified: U
owns:
  - "internal/effcfg/effcfg.go"
  - "internal/effcfg/effcfg_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3, lab half (internal/effcfg/effcfg.go:175).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/effcfg/effcfg.go returns an error naming the row when a scenario row resolves no class instead of Sorceress; test with two classes
- [ ] #2 go run ./cmd/effcfg --app --check and every row of the scenario table still resolve
<!-- AC:END -->
