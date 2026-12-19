---
id: TASK-75113
title: 'runendsave: deterministic save at the stop rule, no re-entry on shutdown'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69042000
card: "runendsave"
branch: agent/sclockstep2
lane: next
verified: U
owns:
  - "internal/d2denv/proc.go"
  - "internal/d2denv/env.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/d2denv/proc_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F7: shutdown re-enters the game, then kills that d2d; the save tick is wall-dependent (ticks 12300-12363 in det-p7).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a test that LeaveGame on shutdown does not start a process
- [ ] #2 the stop rule sends save at its own tick (or stepping freezes once the stop fires); five-run compare IDENTICAL to the last record
- [ ] #3 the shutdown log has no 're-entered' line
<!-- AC:END -->
