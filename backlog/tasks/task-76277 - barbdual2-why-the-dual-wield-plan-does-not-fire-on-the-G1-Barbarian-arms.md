---
id: TASK-76277
title: 'barbdual2: why the dual-wield plan does not fire on the G1 Barbarian arms'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T10:13:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69558000
card: "barbdual2"
serves: "player:barbarian-kills-andariel"
no_milestone: "Barb G1 attempt 3 live check of barbdual"
branch: agent/barbdual2
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Barb arms: off-hand slot 5 holds a weapon in most zone entries once a second one-hand weapon is carried"
started: 2027-01-01
owns:
  - "internal/town/rebuy.go"
  - "internal/town/shop.go"
  - "internal/town/offhand_weapon_test.go"
  - "docs/barbdual.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Root cause found in the arm logs with per-arm counts
- [ ] #2 Town found-gear and vendor shield rules leave a weapon in the off-hand alone, tested for two builds
- [ ] #3 docs/barbdual.md updated; result names the lab read
- [ ] #4 Live check: earned Barb arms: off-hand slot 5 holds a weapon in most zone entries once a second one-hand weapon is carried (live check)
<!-- AC:END -->
