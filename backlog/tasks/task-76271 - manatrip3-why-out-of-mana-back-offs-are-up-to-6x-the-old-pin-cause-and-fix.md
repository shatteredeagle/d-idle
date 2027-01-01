---
id: TASK-76271
title: 'manatrip3: why out-of-mana back-offs are up to 6x the old pin; cause and fix'
status: Verify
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
result: "merged, not verified live. Back-offs (64/vh, all Retreat at PackDanger>=2, a poor hero at the 2-potion recovery floor, clvl 17-18) are a resource/combat rule outside this card (report). Bought-0 share: 98 of 145 were recovery visits with the mana floor met, counted because manaWanted was set before the floor shrink; now set after it (shop.go, log only; 49% to about 24% on the same log). Tests: manatrip3_test.go, Barbarian tests updated for barbmana2 in beltplan_test.go, manarestock_test.go, manatriplog_test.go. Lab re-read: sorc-b arm, back-offs and trips per vh."
evidence: "docs/manatrip3.md; go test -p 1 ./internal/town on the worker host"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab sorc-b read: back-offs per vh, trips per vh"
started: 2027-01-01
owns:
  - "internal/town/chores.go"
  - "internal/town/shop.go"
  - "docs/manatrip3.md"
  - "internal/town/manatrip3_test.go"
  - "internal/town/beltplan_test.go"
  - "internal/town/manarestock_test.go"
  - "internal/town/manatriplog_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-01 10:28'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the back-off rate named from the arm logs, with numbers
- [x] #2 Fix in internal/town with a two-build test
- [ ] #3 Live check: lab sorc-b read: back-offs per vh, trips per vh (live check)
<!-- AC:END -->
