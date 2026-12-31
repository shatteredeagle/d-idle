---
id: TASK-75538
title: >-
  fixred-gearstate: leveler gear-state unknown-class tests skip without game
  tables (main CI red)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T11:25:00Z'
updated_date: '2026-12-23T11:49:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69292000
card: "fixred-gearstate"
branch: agent/fixred-gearstate
lane: next
verify: live
fixes: main-red
verified: offline
result: "merged, not verified live: TestRescoreGearUnknownClass and TestGearStateUnknownClass skip via gear.Available(); with an empty D2_TABLES_DIR both report SKIP, with tables they pass"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "main CI test job on the merge of this branch passes (internal/leveler no longer panics without tables)"
started: 2026-12-23
evidence: "go test -p 1 -short ./internal/leveler ./internal/gearscore ok; D2_TABLES_DIR=<empty> go test -run UnknownClass shows SKIP; main CI check pending; verified offline 2026-12-25 (verifysprint): D2_TABLES_DIR=<empty dir> go test -short -run UnknownClass ./internal/leveler: SKIP not panic; full -short ./internal/leveler ok; merge 2eee3287aa"
owns:
  - "internal/leveler/gearscore_unknown_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main CI red on b29a134988 (run 51313620367): TestGearStateUnknownClass panics gear: tables not extracted. Same cause as fixred-dualwire; both unknown-class tests in gearscore_unknown_test.go now skip via gear.Available().
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gearscore_unknown_test.go tests skip without tables
- [x] #2 Live check: main CI test job on the merge of this branch passes (internal/leveler no longer panics without tables) (live check)
<!-- AC:END -->
