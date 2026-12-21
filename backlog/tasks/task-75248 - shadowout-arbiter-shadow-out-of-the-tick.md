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
verified: U
result: "merged, not verified live. With bot.arbiterControl 0 the tick no longer evaluates the arbiter shadow (no view, no tick line, no starved rows); shadow code stays reachable for the replay and control paths and tests. Dark row bot.arbiterShadow set to retired; the knob was already deleted. CPU profile gain not measured offline."
evidence: "go vet + go test -count=1 -p 1 ./internal/bot ./internal/env ./tools/knobdump (worker host); TestShadowNotOnTheTickByDefault"
partial: true
partial_reason: "AC2 CPU profile with the shadow frames gone needs a live run: lane-lab"
owns:
  - "internal/bot/shadow.go"
  - "internal/bot/shadow_test.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.arbiterShadow.json"
  - "internal/bot/ticklog_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 10, Sonnet, size S. Owner decision 2026-12-20 (A5 answered): the arbiter shadow is retired from the tick. One card covers the file family; every owned path is inside lane-bot. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The shadow is not evaluated on the tick in measured runs or the app; the replay test stays; the dark row is closed
- [ ] #2 Commands-only pair identical; CPU profile shows the shadow frames gone
<!-- AC:END -->
