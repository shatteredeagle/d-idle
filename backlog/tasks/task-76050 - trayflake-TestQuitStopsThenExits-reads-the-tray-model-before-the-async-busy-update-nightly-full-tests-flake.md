---
id: TASK-76050
title: 'trayflake: TestQuitStopsThenExits reads the tray model before the async busy update (nightly full-tests flake)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:17:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 69464000
card: "trayflake"
serves: "infra"
no_milestone: "nightly 52213865147 full-tests failed once (relayed by coordinator 2026-12-27); same family as hbflake"
branch: agent/trayflake
lane: next
verified: U
owns:
  - "cmd/didlebundle/tray_model_test.go"
  - "cmd/didlebundle/tray_model.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
tray_model_test.go:303 'Quit shows the busy icon at once': got {Level:running Icon:ok Status:Active}, 0.00 s; passed in main CI run and the first nightly. Reproduce with go test -count=300 -race -cpu 1 -run TestQuitStopsThenExits ./cmd/didlebundle (nice -n 19). Fix test-side first (wait on the state change per docs/process/timing-tests.md, no wall-clock ceiling); touch tray_model.go only if the test exposes a real race in the model, and say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Failure reproduced (or shown not reproducible with the count used, say which) on a clean tree; test waits for the state change properly; go test -count=300 -race -cpu 1 -run TestQuitStopsThenExits ./cmd/didlebundle passes; go vet and go test -p 1 ./cmd/didlebundle; GOOS=windows go vet ./cmd/didlebundle plus its imports; preflight clean
<!-- AC:END -->
