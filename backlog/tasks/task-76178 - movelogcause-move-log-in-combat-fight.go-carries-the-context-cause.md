---
id: TASK-76178
title: 'movelogcause: move log in combat fight.go carries the context cause'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T02:24:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: low
ordinal: 69523000
card: "movelogcause"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/movelogcause
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "telemetry only"
started: 2026-12-29
owns:
  - "internal/combat/fight.go"
  - "internal/combat/fight_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Paladin 3610: the 16-fight zero-kill burst at the gate door is the boss runner's 1000 ms slice ending (context deadline exceeded), but the log never says so. Hero lane card, filed by lane-bot at the coordinator's word (TASK-76173 a).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 move() logs context.Cause when the ctx ended the walk (fight.go:1169 currently logs only when ctx.Err()==nil)
- [ ] #2 Test; coordinate with fightenderr2 (end=aborted telemetry, #4668) so the two do not collide
- [ ] #3 Live check: telemetry only (live check)
<!-- AC:END -->
