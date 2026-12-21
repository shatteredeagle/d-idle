---
id: TASK-75246
title: 'causefields-bot: one cause line per town entry'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:38:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75266
priority: medium
ordinal: 69137000
card: "causefields-bot"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1221b
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "internal/bot/loop.go"
  - "cmd/d2bot/d2dwire.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 7, Sonnet, size S. Depends on causefields-hero, filed after lanesplit (no --after yet because that card is not filed). Do not start before it exists. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every town entry writes one line with a cause (the 25 percent that write none today included)
- [ ] #2 Count of town entries equals count of cause lines on one saved-seed run; commands-only pair identical (no behaviour change)
<!-- AC:END -->
