---
id: TASK-76270
title: 'beltrestock: restock the belt before field and gate entry; why potion-not-drunk fired at 48 percent life'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T09:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69557000
card: "beltrestock"
serves: "player:barbarian-kills-andariel"
no_milestone: "Barb G1 attempt 3 read"
branch: agent/beltrestock
lane: next
verify: live
verified: U
result: "merged, not verified live: root cause from the 129547-9 logs (by log read): 70 percent of field-entry-no-kit lines are poverty (gold under 50, nothing to buy), the rest a shop chore failed by a stuck NPC-menu flag (shop failed 8/67/10 times, ~100 empty-portal quiet windows) and then counted as a restock visit; fix retries the shop once and does not count a failed shop; offline tests on Barbarian and Sorceress"
evidence: "go test ./internal/town -run FailedShop (fails without the fix, passes with it); logs ~/.cache/andyrecert/exp-g1-bar-2027-01-01"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Barb G1 arms: field-entry-no-kit lines per arm near 0 and no potion-not-drunk RED"
started: 2027-01-01
owns:
  - "internal/town/chores.go"
  - "internal/town/beltrestock_test.go"
  - "internal/town/sim/sim.go"
  - "internal/town/sim/input.go"
exclusive: []
contracts: []
updated_date: '2027-01-01 15:59'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause of field-entry-no-kit and potion-not-drunk named from the 129547-9 logs
- [x] #2 A failed shop chore is retried once and does not count as a restock visit for the empty-portal quiet window
- [x] #3 Tests on two builds
- [ ] #4 Live check: earned Barb G1 arms: field-entry-no-kit lines per arm near 0 and no potion-not-drunk RED (live check)
<!-- AC:END -->
