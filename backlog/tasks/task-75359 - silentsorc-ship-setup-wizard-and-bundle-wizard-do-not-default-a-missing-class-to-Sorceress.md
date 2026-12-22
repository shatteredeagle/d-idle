---
id: TASK-75359
title: 'silentsorc-ship: setup wizard and bundle wizard do not default a missing class to Sorceress'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:58:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 69218000
card: "silentsorcs"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/silentsorcs
lane: next
verified: U
owns:
  - "cmd/d2dsetup/wizardclass.go"
  - "cmd/didlebundle/wizard.go"
  - "internal/setup/steps.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3, ship half (wizardclass.go:49, wizard.go:93, steps.go:376). Check the real owns lines against tools/lanes before editing; a path outside the ship lane goes in the report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A plan table with no class header and an empty CharClass return an error that names the table or step instead of listing or clicking Sorceress; tests for two classes
- [ ] #2 GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate stays clean
<!-- AC:END -->
