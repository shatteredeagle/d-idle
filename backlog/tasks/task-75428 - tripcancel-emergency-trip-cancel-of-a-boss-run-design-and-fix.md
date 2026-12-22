---
id: TASK-75428
title: 'tripcancel: emergency trip cancel of a boss run, design and fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T19:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69239000
card: "tripcancel"
no_milestone: "bot lane fix on the necrogate follow-up"
branch: agent/tripcancel
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a necro Andariel arm shows fewer 'cancelled from outside ... town trip due' lines per attempt"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/bot/journal.go"
  - "internal/bot/stagehold.go"
  - "internal/bot/stagehold_test.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: a necro Andariel arm shows fewer 'cancelled from outside ... town trip due' lines per attempt (live check)
<!-- AC:END -->
