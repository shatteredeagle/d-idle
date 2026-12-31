---
id: TASK-76257
title: 'barbmana2: Barbarian manaNeed 1 (belt hp hp hp mp), clvl 6 mana gate as build data'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T22:29:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69552000
card: "barbmana2"
serves: "player:the Barbarian carries and drinks mana like SoloLeveling"
no_milestone: "owner rule 2026-12-23 SoloLeveling alignment for every class (barbalign cards)"
branch: agent/barbmana2
lane: now
verified: U
owns:
  - "internal/d2/classtraits.json"
  - "internal/d2/classtraits_test.go"
  - "internal/bot/shrine_test.go"
  - "internal/bot/shrinestep_test.go"
  - "internal/d2/classtraits.go"
  - "internal/bot/shrine.go"
  - "internal/bot/shrinestep.go"
  - "internal/resource/**"
  - "internal/combat/hard.go"
  - "internal/combat/rules.go"
  - "internal/combat/hard_test.go"
  - "internal/combat/rules_test.go"
  - "internal/combat/elside_test.go"
  - "internal/town/shop.go"
  - "internal/town/planshadow.go"
result: "merged, not verified live. classtraits.json Barbarian manaNeed 0 -> 1 plus new trait manaFromClvl (Barbarian 6, every other class 0 = no gate; d2.ManaNeedAt, resource.ManaNeedAtLevel, unknown class errors). Below clvl 6 the Barbarian is as before (need 0). From clvl 6, per consumer: belt hp hp hp mp (PlanFor/PlanForBuild); mana potion drinking in a fight (PotionPolicy, Hell mana-burn refill); mana shrine and refilling shrine taken (ShrineNeed.Level); shop buys mana as a low-use class (ManaBuy need 1: after HPFirst healing, kit affordable, max 2 per visit) and the supply shadow asks need 1; mana-burn watch and Mana Burn plan (kill first, reserve 40, no melee in Nightmare/Hell). Unchanged because they ask need >= 2: kit gate, route guard, pack buffer mana, town trip on empty mana, tower kit mana, caster shop rule. Sorceress unchanged at every level. Files: classtraits.json/.go, resource manaheavy/potion, combat hard/rules, town shop/planshadow, bot shrine/shrinestep and their tests."
evidence: "go test -p 1 internal/d2 resource combat bot supply town pass; TestManaNeedAt, TestPlanFor, TestShrineWanted, TestShrinePick, TestPotionPolicy cover Sorceress and Barbarian at clvl 5 and 6"
exclusive: []
contracts: []
updated_date: '2026-12-31 23:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-hero barbmana finding TASK-76225 (branch agent/barbmana 48f5346cd0, tests and doc). SL belt column hp hp hp mp from clvl 6. Set classtraits Barbarian.manaNeed 0 -> 1, update the tests that pin 0 (internal/d2/classtraits_test.go c == Barbarian want 0; internal/bot/shrine_test.go TestShrineWanted cases 3 and 4; internal/bot/shrinestep_test.go TestShrinePick 'mana shrine not for a melee class'). manaNeed also gates the mana shrine and mana drinking: decide explicitly and state in the result. Build flexibility: no class literal in Go, the clvl gate is a data field. CFG ALONE in the queue if it moves a config hash. Done when tests pass and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/d2/classtraits.json Barbarian.manaNeed is 1 and the clvl from which the mana belt column and mana drinking start is a per-build data field (default = today's behaviour, Barbarian 6)
- [x] #2 tests pinning manaNeed 0 are updated and the new rule is tested against Sorceress and Barbarian; the result says whether a melee Barbarian takes mana shrines and drinks mana (SL does)
<!-- AC:END -->
