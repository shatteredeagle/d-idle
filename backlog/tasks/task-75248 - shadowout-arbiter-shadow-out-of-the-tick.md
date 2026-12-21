---
id: TASK-75248
title: 'shadowout: arbiter shadow out of the tick'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:39:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69139000
card: "shadowout"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "internal/bot/shadow.go"
  - "internal/bot/shadow_test.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.arbiterShadow.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 10, Sonnet, size S. Owner decision 2026-12-20 (A5 answered): the arbiter shadow is retired from the tick. One card covers the file family; every owned path is inside lane-bot. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The shadow is not evaluated on the tick in measured runs or the app; the replay test stays; the dark row is closed
- [ ] #2 Commands-only pair identical; CPU profile shows the shadow frames gone
<!-- AC:END -->
