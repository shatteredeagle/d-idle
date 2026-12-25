---
id: TASK-75814
title: 'tslogminute: log weapon, ammo and refusals on the minute line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:39:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75813
priority: medium
ordinal: 69389000
card: "tslogminute"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tslogminute
lane: next
ship: on
evidence: minute line shows weapon and ammo; refusal counters by reason
verified: U
owns:
  - "internal/bot/observe.go"
  - "internal/bot/counters.go"
  - "internal/bot/minute_signals_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 5, log part (section 2 rows 4, 7, 11). The minute line is written in internal/bot/observe.go (bot lane, not hero as the plan row says; coordinator note). Add weapon class and ammo count (from tslogweapon) and refusal counters by reason (step refused, combat escape blocked) to the minute line; keep the line's keys readable by cmd/d2soak ParseMinuteLines. Damage taken per monster class in area summary only if cheap (row 11), else say so in the result. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Minute line carries weapon class and ammo count
- [ ] #2 Minute line carries refusal counters by reason, cumulative, so a per-hour rate is computable
- [ ] #3 cmd/d2soak ParseMinuteLines still parses the line (test)
- [ ] #4 Row 11 hit source: added to area summary only if cheap, else the result says it stays a death-line read
- [ ] #5 go vet and go test ./internal/bot -p 1 pass for the changed tests
<!-- AC:END -->
