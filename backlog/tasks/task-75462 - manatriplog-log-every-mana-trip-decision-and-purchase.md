---
id: TASK-75462
title: 'manatriplog: log every mana trip decision and purchase'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T22:48:00Z'
updated_date: '2026-12-23T02:52:00Z'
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
result: "merged, not verified live: NeedsTrip logs 'mana trip: planner fires' (key mp); shopVisit logs 'mana trip: bought N (belt M)' with pack, gold, clvl; log only, no behaviour change"
evidence: "go test -p 1 ./internal/town (TestManaTripLogLine, Sorceress and Barbarian)"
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
- [x] #1 One slog line 'mana trip' when the potion purchase completes (the polled planner is not logged, no dedupe) (bought, belt, pack, gold, clvl); no behaviour change
- [ ] #2 Live check: an arm log shows 'mana trip: bought N (belt M)' per trip (live check)
<!-- AC:END -->
