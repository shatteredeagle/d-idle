---
id: TASK-75404
title: 'shopsecondweapon: shop planner buys and keeps the second weapon'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T18:11:00Z'
updated_date: '2026-12-22T23:15:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75341
priority: medium
ordinal: 69232000
card: "shopsecondweapon"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/shopsecondweapon
lane: next
verify: live
verified: offline
result: "merged, not verified live: PlanBuysFor/ChooseGearFor in the shop plan and the pack-trim keep, so a Barbarian from clvl 18 buys and keeps a second one-hand weapon; Sorceress and clvl 6 unchanged. Data-driven via gear.NeedsPair; no knob or gates.json change."
live_check: "a Barbarian clvl 18 shop visit buys a second one-hand weapon"
owns:
  - "internal/leveler/shop.go"
  - "internal/leveler/dualwire_test.go"
exclusive: []
contracts: []
evidence: go vet ./internal/leveler; go test -p 1 ./internal/leveler (TestPlanBuysForSecondWeapon)
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PlanBuysFor and the shop pack-trim use ChooseGearFor
- [x] #2 tests: Barbarian buys, Sorceress and clvl 6 do not
- [ ] #3 Live check: a Barbarian clvl 18 shop visit buys a second one-hand weapon (live check)
<!-- AC:END -->
