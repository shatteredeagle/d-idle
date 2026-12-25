---
id: TASK-75589
title: 'slshop: vendor gear shopping by tier with a gold reserve, town side (M6)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T16:24:00Z'
updated_date: '2026-12-24T01:32:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69310000
card: "slshop"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slshop
lane: next
partial: true
partial_reason: "town side only; the leveler card is separate"
result: "merged, not verified live: Town.ShopUpgrades buys a better launcher or armor piece from the act gear vendor above the 10000/20000/30000 pack-gold reserve; wired into the Chores list after the shop step (gearshop); the leveler side is slshopleveler"
verified: U
evidence: "go test -p 1 -count=1 -run TestShopUpgrades ./internal/town (Amazon bow, Paladin armor, reserve per difficulty, player lock, unknown difficulty)"
owns:
  - "internal/town/shop.go"
  - "internal/town/chores.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G4, M6.
Owner decision 2026-12-23 item 2: add vendor gear shopping by tier for the bot (SoloLeveling `Town.shopItems`): buy a tier-better wearable from the open vendor when gold minus cost stays above 10 000 / 20 000 / 30 000 by difficulty. The amazonboss2 Amazon wore the starting Short Bow with 150 717 gold spent on consumables.
Done when: town buy path plus two-class test (Amazon bow, Paladin armour). Leveler side is card slshopleveler.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Town buys a tier-better wearable above the gold reserve, two-class test
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED: ShopUpgrades logs nothing of its own. The 'gearshop' chore ran in SXA26717, SXBC6715, SXBT6714 (pin contains f7742074e8) but no wearable was bought by it: the only wearable 'shop: bought' lines are the rebuy path (Belt at gold 10236 in SXBT6715, preceded by 'rebuy: stock seen') and launcher purchases below the reserve. Needed: a gearshop purchase (equip right after a bought armor or launcher with gold over the reserve) or a log line in ShopUpgrades.
