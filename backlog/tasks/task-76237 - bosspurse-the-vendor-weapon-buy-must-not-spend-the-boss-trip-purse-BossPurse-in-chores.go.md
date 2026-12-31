---
id: TASK-76237
title: 'bosspurse: the vendor weapon buy must not spend the boss-trip purse (BossPurse in chores.go)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T16:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69548000
card: "bosspurse"
serves: "player:barbarian-kills-andariel"
no_milestone: "worker card: no initiative milestone fits"
branch: agent/bosspurse
lane: next
verify: live
verified: U
result: "weapon/gear shop reserves now include plan.BossPurse (Town.purseFloor); GearDecisions workaround removed from TestBossPurseStaysInThePack; merged, not verified live"
evidence: "go test on the worker host -p 1 ./internal/town ok"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned G1 row: boss-trip purse stays at the plan BossPurse after a weapon buy"
started: 2026-12-31
owns:
  - "internal/town/chores.go"
  - "internal/town/shop.go"
  - "internal/town/town.go"
  - "internal/town/purserig_test.go"
  - "docs/bosspurse.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 21:46'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to barbweapon (TASK-76227, agent/barbweapon efd28d7807): start only after that branch is on main. The vendor weapon buy takes about 1000 gold from the boss purse (ended 1978, test expects 2000+). Fix in the chore plan (chores.go BossPurse) or by passing the purse floor into the shop reserve. Two-class test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The weapon shop buy (shop.go stockUpgrade, weaponShopReserve) leaves plan.BossPurse in the purse; the weapon buy never drops gold below it
- [x] #2 TestBossPurseStaysInThePack and choresAtRouteStage run with GearDecisions at its default again (remove the GearDecisions=0 workaround added by barbweapon)
- [ ] #3 Live check: earned G1 row: boss-trip purse stays at the plan BossPurse after a weapon buy (live check)
<!-- AC:END -->
