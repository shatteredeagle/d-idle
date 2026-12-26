---
id: TASK-75900
title: >-
  stallstop: runner stall stop on PLAYED minutes with verdict RED and a state
  signature
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T14:54:00Z'
updated_date: '2026-12-26T16:37:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69409000
card: "stallstop"
no_milestone: "lab redesign stage 1"
branch: agent/stallstop
result: "stall stopper + budget.stall_lines/stall_signals merged; replay over 109 stored arms fires on the 7 A.5 arms (and 6 older 12-23 arms), on none that killed Andariel afterwards; run.go hook applied; not verified live"
evidence: "go test -count=1 -run Stall ./cmd/d2scenario (replay 195 s, not -short); go test ./internal/scenario"
lane: next
verified: U
owns:
  - "cmd/d2scenario/stop.go"
  - "cmd/d2scenario/stall.go"
  - "cmd/d2scenario/run.go"
  - "internal/scenario/official.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/stallbudget_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "the one live arm (run by the lab lead) is open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row stallstop. Owner/coordinator note 2026-12-26: play-minute based, NOT the virtual-minute rule (the virtual rule would have stopped 6 arms that later killed). Owning lane of the Go paths is not lab (tools/lanes/check.py --lane-of): the coordinator decides the lane; lab lead only files the card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the runner stops an arm whose played minutes (not virtual minutes) show no progress signal for a window, verdict RED with a state signature in the result
- [ ] #2 replay over the stored minute rows fires on the seven arms of A.5 and on none that later kills; one live arm confirms
<!-- AC:END -->
