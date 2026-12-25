---
id: TASK-75462
title: 'manatriplog: log every mana trip decision and purchase'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:48:00Z'
updated_date: '2026-12-25T21:30:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69250000
card: "manatriplog"
no_milestone: "instrumentation of card manatripgate 75268"
branch: "agent/board-1223c"
lane: next
verify: live
verified: live
result: "verified in a stored Earned arm (owner decision 2026-12-25, mechanism assert): mechanism line fires per trip in an Earned arm: 931 'mana trip: bought N (belt M)' lines with pack, gold, clvl in SXN26709 (night-2026-12-24-AF, Necromancer, pin cae250f5c8, ledger run_label Earned, writes_after_start 0); 371 in SXA26717 (Amazon, same pin). The 'planner fires' line count is 0 (the card records the purchase line only). Earlier result: merged, not verified live: NeedsTrip logs 'mana trip: planner fires' (key mp); shopVisit logs 'mana trip: bought N (belt M)' with pack, gold, clvl; log only, no behaviour change"
evidence: "stored log read 2026-12-25: grep -c 'mana trip: bought' = 931 (SXN26709), 371 (SXA26717); git merge-base --is-ancestor 20b2290260 cae250f5c8 yes"
live_check: "an earned run logs 'mana trip: bought N (belt M)' per trip"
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
- [x] #2 Live check: an arm log shows 'mana trip: bought N (belt M)' per trip (live check)
<!-- AC:END -->
