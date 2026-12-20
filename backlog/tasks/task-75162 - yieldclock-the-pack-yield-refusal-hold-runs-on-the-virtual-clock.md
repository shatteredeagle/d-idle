---
id: TASK-75162
title: 'yieldclock: the pack-yield refusal hold runs on the virtual clock'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T21:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69084000
card: "yieldclock"
branch: agent/yieldclock
lane: next
verified: U
owns:
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/bot/yield_test.go"
  - "internal/bot/yield.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
t6stretch2 section 2: internal/bot/yield.go:84-89 returns at once while now().Before(heldUntil) with now = wall because YieldDeps.Now is nil; the delayed run therefore takes the hold at a different time than the plain one and the commands diverge (A reads state from the walk, C from PackYield). Changes a game command.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 YieldDeps.Now is set from the env clock (e.Clock.Now) in cmd/d2bot/behaviors.go packYield and internal/d2dcombat/rig.go yield, as Options.Now was for tooltips; wall mode unchanged; fake-clock test: hold 2 s, two calls inside and one after
- [ ] #2 the delayed T6 pair (DELAY_RUN=B DELAY_MS=8) compares identical through game 4 (record 326173, tick 16043 in the stretch2 run)
<!-- AC:END -->
