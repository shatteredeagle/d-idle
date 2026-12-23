---
id: TASK-75462
title: 'manatriplog: log every mana trip decision and purchase'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T22:48:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69250000
card: "manatriplog"
no_milestone: "instrumentation of card manatripgate 75268"
branch: agent/manatriplog
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an arm log shows 'mana trip: bought N (belt M)' per trip"
started: 2026-12-22
owns:
  - "internal/town/chores.go"
  - "internal/town/manatriplog_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable tracker 75268: no mana-trip lines in arm logs. Log only, not CFG. Hero lane card run on coordinator authority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One slog line 'mana trip' when the planner fires the mana trip and when the purchase completes (bought, belt, pack, gold, clvl); no behaviour change
- [ ] #2 Live check: an arm log shows 'mana trip: bought N (belt M)' per trip (live check)
<!-- AC:END -->
