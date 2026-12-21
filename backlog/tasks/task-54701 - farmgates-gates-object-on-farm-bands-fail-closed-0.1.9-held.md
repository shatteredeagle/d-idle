---
id: TASK-54701
title: 'farmgates: gates object on farm bands, fail closed (0.1.9, held)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T04:02:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 36904000
card: "farmgates"
no_milestone: "0.1.9 held, never queue before the 0.1.8 cut"
branch: agent/land019-p4
lane: later
verified: offline
evidence: "go test -p 1 -count=1 ./internal/plandata ./internal/bot ok"
result: "offline-verified: go test ./internal/plandata ./internal/bot ok 2026-12-20 (fail-closed gates, runtime tests, no shipped band relied on it until TASK-57300); consumer card stays open."
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband_gates_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan.go"
  - "internal/bot/goal.go"
  - "internal/bot/leveling.go"
  - "internal/bot/resource.go"
  - "internal/bot/plan_farmgates_test.go"
  - "internal/bot/plan_farmgates_runtime_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gates schema + PickWith, fail closed, no shipped band uses it
- [x] #2 tests two classes
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/plandata ./internal/bot ok 2026-12-20 (fail-closed gates, runtime tests, no shipped band relied on it until TASK-57300); consumer card stays open.
