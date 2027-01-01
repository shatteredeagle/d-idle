---
id: TASK-76227
title: 'barbweapon: keep a ground one-hand weapon that beats the worn one, and let gearshop buy a better vendor weapon'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T15:29:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69547000
card: "barbweapon"
serves: "player:barbarian-kills-andariel"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/barbweapon
lane: now
verify: live
verified: U
result: "merged, not verified live: ground need weaponupgrade (rules engine + pickit via Ctx.WornMelee) keeps a better one-hand weapon; gear shop buys a vendor melee weapon over a 1000 gold reserve; two-class tests green; live box open"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned G1 Barbarian row whose zone-entry lines show weapon damage above the starting 3-6 by clvl 9"
started: 2026-12-31
evidence: "go test -p 1 ./internal/loot ./internal/lootrules ./internal/town (D2_MPQ_DIR set) green: TestBarbarianKeepsBetterOneHandWeapon, TestShopBuysBetterOneHandWeapon"
owns:
  - "internal/lootrules/"
  - "internal/loot/"
  - "internal/town/shop.go"
  - "internal/town/shop_weapon_test.go"
  - "internal/town/town.go"
  - "internal/town/town_test.go"
  - "internal/town/purserig_test.go"
  - "docs/barbweapon.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 17:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-31 (lanedec-barbalign TASK-76223, coordinator): main cause next to barbdual. The G1 retry Barbarian still swung 3-6 at clvl 12: g-junk (starter.json:46, pickit_starter.json:48) left a superior Scepter on the ground and gearshop logged (not needed). See docs/barbdual.md on agent/barbdual. Queue right after barbdual.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ground rule (internal/lootrules starter.json + internal/loot/pickit_starter.json): a one-hand melee weapon (normal or superior included) whose base average damage beats the worn main or pair weapon is kept (need weaponupgrade, tier B) instead of dropped by g-junk; class-neutral via the build's weapon rules, no class check in Go
- [x] #2 Gear shop: NeedShopUpgrade fires on a weapon slot whose best vendor base, affordable over the reserve, beats the worn one; ShopUpgrades buys it
- [x] #3 Tests on two classes: the Barbarian keeps or buys a better one-hand weapon at clvl 9 over the Hand Axe, and a second class (Paladin or Sorceress) follows its own weapon rule without a regression
- [ ] #4 Live check: earned G1 Barbarian row whose zone-entry lines show weapon damage above the starting 3-6 by clvl 9 (live check)
<!-- AC:END -->
