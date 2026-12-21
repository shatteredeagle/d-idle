---
id: TASK-2201
title: 'respecwire: fill RespecState.Owned from the hero scan and run the gear trigger in the dark respec driver'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T20:34:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies:
  - TASK-1661
priority: low
ordinal: 2151000
card: "respecwire"
branch: agent/respecmerc
lane: later
verified: S
result: "follow-up wiring card, not started; the pure part is on cards 1905 and 1906; not verified live"
partial: true
partial_reason: "wiring not started, filed as a follow-up"
owns:
  - "internal/bot/respecdriver_wire.go"
exclusive: []
contracts: []
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the dark respec driver needs the owned-gear counts and the gear trigger (cards 1905, 1906) wired in. Done when: RespecState.Owned is filled from inventory, stash and worn items and the gear trigger runs in the driver, tested for two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owned counts come from inventory, stash and worn
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: not started; respecdriver_wire.go does not exist and the driver itself is In Progress on TASK-1661 (agent/respecdriver), so TASK-1661 is its dependency; lane later.
<!-- SECTION:NOTES:END -->
