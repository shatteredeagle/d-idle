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
branch: agent/lab-cards-2026-12-22c
lane: next
verified: U
result: "merged, not verified live. With bot.arbiterControl 0 the tick no longer evaluates the arbiter shadow (no view, no tick line, no starved rows); shadow code stays reachable for the replay and control paths and tests. Dark row bot.arbiterShadow set to retired; the knob was already deleted. CPU profile gain not measured offline. lane-lab CPU read 2026-12-22 (30 s sidecar CPU pprof per arm, same row level.fresh-andariel-sorc-b, pprof -focus shadowView|shadowTick|shadowNow|arbiter.(*Shadow)|arbCompare): before shadowout (merge ffc8c7c224, 2026-12-21 00:45; arms A3009/A3010/A3011 at pin ca943f4844) shadow frames 0.07 / 0.08 / 0.21 percent of CPU samples (0.01, 0.01, 0.02 s of 13.84, 13.04, 9.60 s); after (K3009 K3010 K3011 at cfb6f20197, O3010 at 468f301b1e) 0 s of 11.59, 14.45, 11.13, 11.04 s = 0 percent: the shadow frames are gone, the gain is below 0.3 percent of the profile. Commands-only pair identical is not shown (pair.sh same-binary floor fails: tick-15 divergence on the old binary)."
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
