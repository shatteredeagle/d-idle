---
id: TASK-75596
title: 'slpaldrink: Paladin SL drink row 75/55 and Sorceress rejuv 50 (M9)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T16:27:00Z'
updated_date: '2026-12-24T01:50:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75336
priority: medium
ordinal: 69317000
card: "slpaldrink"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slpaldrink
lane: next
result: "merged, not verified live: Paladin drink row 75/55 on five profiles, Sorceress rejuvPct 50 on seven (new DrinkRule.RejuvPct); two-class test in internal/combat/drinkrule_test.go"
evidence: "the worker host, CI env, nice 19: go test -short -p 4 on internal/combat/..., internal/bot, cmd/d2scenario, internal/scenario/..., cmd/d2bot, internal/automation/... all ok; branch agent/slpaldrink"
verified: U
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/drinkrule.go"
  - "internal/combat/drinkrule_test.go"
  - "internal/combat/potioneffect_test.go"
  - "internal/combat/testdata/drinksource.golden.txt"
  - "internal/bot/goal_drink_sites_test.go"
  - "internal/bot/resource_drink_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S1, M9.
Align: `drink {lifePct 75, manaPct 55}` on the five Paladin profiles (today 55 / 25 from knobs) and a `rejuvPct` field on `DrinkRule`, Sorceress 50 (today 40). Config card: goes alone.
Done when: both rows in profiles.json, test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Paladin and Sorceress drink rows at SoloLeveling values, two-class test
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

PARTIAL: Paladin half PASS: night-2026-12-24-AF SXPR6393/6396 (pin ff797a3a55 contains 33bcb85a70, Earned) life-line hp drinks reach life_pct 75 (250 of 252 above 55); pre-merge Paladin arms max 49 to 54 (night-2026-12-23-W SXP26701, R SXAB6210). Sorceress rejuvPct 50 half NOT-EXERCISED: no drink line names the rejuv threshold; rv drinks of the Sorceress arms are life-line drinks at 50 to 76 percent before and after the merge. Needed: a drink log field (rule/threshold) or a decision to close on the Paladin half.
