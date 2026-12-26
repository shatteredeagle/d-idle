---
id: TASK-75850
title: 'escapetotal: cumulative escape-blocked counter for the minute line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T23:35:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69395000
card: "escapetotal"
no_milestone: "coordinator ask 2026-12-25, minute line TASK-75814"
branch: agent/escapetotal
lane: next
ship: on
evidence: gofmt -l; go vet ./internal/combat ./internal/bot; go test -p 1 ./internal/combat ok
result: 'merged, not verified live'
verified: U
owns:
  - "internal/combat/escapelog.go"
  - "internal/combat/escapelog_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 EscapeBlockedTotal() uint64 counts every EscapeBlocked ok in noteEscapeBlocked before the dedupe
- [x] #2 Two-build test: counter advances once per blocked call, not when not blocked
- [x] #3 No change to Decide or log lines
<!-- AC:END -->
