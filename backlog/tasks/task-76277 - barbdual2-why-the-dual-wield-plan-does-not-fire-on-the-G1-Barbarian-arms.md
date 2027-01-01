---
id: TASK-76277
title: 'barbdual2: why the dual-wield plan does not fire on the G1 Barbarian arms'
status: Verify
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
result: "merged, not verified live: root cause is town.foundGear re-wearing the shield after each leveler off-hand swap (17/10/13 swaps, 18/12/13 shield re-wears in arms 129547/8/9); fixed in town; test skips without game tables. Lab read: earned Barb arm, worn at zone entry slot 5 holds a weapon."
evidence: "arm logs exp-g1-bar-2027-01-01 (gear equip, equip: found gear worn); go vet and go test of internal/town gear loot lootrules"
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
updated_date: '2027-01-01 16:27'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause found in the arm logs with per-arm counts
- [x] #2 Town found-gear and vendor shield rules leave a weapon in the off-hand alone, tested for two builds
- [x] #3 docs/barbdual.md updated; result names the lab read
- [ ] #4 Live check: earned Barb arms: off-hand slot 5 holds a weapon in most zone entries once a second one-hand weapon is carried (live check)
<!-- AC:END -->
