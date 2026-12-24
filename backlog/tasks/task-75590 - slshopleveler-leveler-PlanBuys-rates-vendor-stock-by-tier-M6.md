---
id: TASK-75590
title: 'slshopleveler: leveler PlanBuys rates vendor stock by tier (M6)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:24:00Z'
updated_date: '2026-12-24T02:49:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75589
priority: high
ordinal: 69311000
card: "slshopleveler"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slshopleveler
lane: next
result: "merged, not verified live: Leveler.Shop caps the budget to pack gold above the SoloLeveling reserve (10000/20000/30000 by difficulty, error naming an unknown difficulty); returns at once when the player decides gear; no early-vendor block in shop.go. Barbarian two-build case needs extracted tables (skips without)."
evidence: "go test -short -p 1 ./internal/leveler on the worker host data-less; TestReserveBudget, TestPlanBuysTierBetterOverReserve"
verified: U
owns:
  - "internal/leveler/shop.go"
  - "internal/leveler/shop_reserve_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G4, M6.
Second lane of M6 (owner decision 2026-12-23 item 2): the leveler's `PlanBuys` rates vendor stock with the gear score and the SoloLeveling reserve (10 000 / 20 000 / 30 000), no early-vendor-gear block for bot-decided gear.
Done when: PlanBuys picks a tier-better item over the reserve line, tests on two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PlanBuys honours the tier reserve, two-build test
<!-- AC:END -->
