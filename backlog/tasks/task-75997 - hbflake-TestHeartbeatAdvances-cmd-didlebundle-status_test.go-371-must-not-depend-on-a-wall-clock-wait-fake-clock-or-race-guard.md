---
id: TASK-75997
title: 'hbflake: TestHeartbeatAdvances (cmd/didlebundle/status_test.go:371) must not depend on a wall-clock wait (fake clock or race guard)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T20:33:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 69447000
card: "hbflake"
no_milestone: "known flake, first cifast main run 52166487217 red on it"
branch: agent/hbflake
lane: next
verified: U
owns:
  - "cmd/didlebundle/status_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Default unit tests must not depend on a wall-clock ceiling (AGENTS.md; docs/process/timing-tests.md). If the fix needs a change to a non-test file of cmd/didlebundle (bundle content = 0.1.11 tag path) the card must be merged AFTER the 0.1.11 cut and the worker says so; a test-only change is safe before it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHeartbeatAdvances passes 200 times in a row with go test -count=200 -run TestHeartbeatAdvances ./cmd/didlebundle (also under -race and with -cpu 1) with no wall-clock ceiling (docs/process/timing-tests.md rules 1-2: fake clock or race guard)
- [ ] #2 per-package go vet and go test -p 1 ./cmd/didlebundle; GOOS=windows go vet ./cmd/didlebundle plus its imports; cause stated in the card result
<!-- AC:END -->
