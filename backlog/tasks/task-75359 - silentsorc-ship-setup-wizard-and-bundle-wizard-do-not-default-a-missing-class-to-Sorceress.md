---
id: TASK-75359
title: >-
  silentsorc-ship: setup wizard and bundle wizard do not default a missing class
  to Sorceress
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T13:58:00Z'
updated_date: '2026-12-22T20:23:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 69218000
card: "silentsorcs"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/silentsorc-ship
lane: next
verified: U
result: "A plan table without a class header is an error naming the file (d2dsetup planTables, didlebundle planClassIDs); the create-character step errors on an empty class and the web hold also waits for a class. Tests with sorceress and necromancer/amazon. Merged, not verified live (offline unit tests only)."
evidence: "go vet + go test -p 1 ./cmd/d2dsetup ./cmd/didlebundle ./internal/setup; GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate"
owns:
  - "cmd/d2dsetup/wizardclass.go"
  - "cmd/didlebundle/wizard.go"
  - "internal/setup/steps.go"
  - "internal/setup/setup_test.go"
  - "cmd/d2dsetup/wizardclass_test.go"
  - "cmd/didlebundle/wizard_test.go"
  - "internal/setup/web_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3, ship half (wizardclass.go:49, wizard.go:93, steps.go:376). Check the real owns lines against tools/lanes before editing; a path outside the ship lane goes in the report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A plan table with no class header and an empty CharClass return an error that names the table or step instead of listing or clicking Sorceress; tests for two classes
- [x] #2 GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate stays clean
<!-- AC:END -->
