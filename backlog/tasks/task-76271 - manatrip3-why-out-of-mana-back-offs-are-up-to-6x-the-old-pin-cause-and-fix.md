---
id: TASK-76271
title: 'manatrip3: why out-of-mana back-offs are up to 6x the old pin; cause and fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T09:54:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69558000
card: "manatrip3"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 4"
branch: agent/manatrip3
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab sorc-b read: back-offs per vh, trips per vh"
started: 2027-01-01
owns:
  - "internal/town/chores.go"
  - "internal/town/shop.go"
  - "docs/manatrip3.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause of the back-off rate named from the arm logs, with numbers
- [ ] #2 Fix in internal/town with a two-build test
- [ ] #3 Live check: lab sorc-b read: back-offs per vh, trips per vh (live check)
<!-- AC:END -->
