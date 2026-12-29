---
id: TASK-76133
title: 'quitflake: join the Quit stop run in TestQuitStaysWhenStopFails'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T05:17:00Z'
labels:
  - bot
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 69507000
card: "quitflake"
serves: "infra"
no_milestone: "nightly flake"
branch: agent/quitflake
lane: next
verified: U
owns:
  - "cmd/didlebundle/tray.go"
  - "cmd/didlebundle/tray_model.go"
  - "cmd/didlebundle/tray_model_test.go"
result: 'fixed; 300 runs plain and race cpu 1,4 x100 under load pass; not verified live'
evidence: 'go test -count=300 -run TestQuitStaysWhenStopFails ./cmd/didlebundle (failed before, passes after)'
exclusive: []
contracts: []
updated_date: '2026-12-29 14:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nightly 2026-12-28 red: TempDir RemoveAll 'directory not empty'. stopAndExit abandons its stop run goroutine after QuitWait; the test returned while it still wrote into data/. Fix: trayApp.stopRun WaitGroup, the test cancels ctx and joins.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestQuitStaysWhenStopFails no longer leaves a writer in the TempDir (300 runs, -race -cpu 1,4 under load)
<!-- AC:END -->
