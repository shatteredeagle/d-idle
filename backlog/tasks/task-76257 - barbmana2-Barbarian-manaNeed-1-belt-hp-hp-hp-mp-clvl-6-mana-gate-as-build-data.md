---
id: TASK-76257
title: 'barbmana2: Barbarian manaNeed 1 (belt hp hp hp mp), clvl 6 mana gate as build data'
status: Proposed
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-hero barbmana finding TASK-76225 (branch agent/barbmana 48f5346cd0, tests and doc). SL belt column hp hp hp mp from clvl 6. Set classtraits Barbarian.manaNeed 0 -> 1, update the tests that pin 0 (internal/d2/classtraits_test.go c == Barbarian want 0; internal/bot/shrine_test.go TestShrineWanted cases 3 and 4; internal/bot/shrinestep_test.go TestShrinePick 'mana shrine not for a melee class'). manaNeed also gates the mana shrine and mana drinking: decide explicitly and state in the result. Build flexibility: no class literal in Go, the clvl gate is a data field. CFG ALONE in the queue if it moves a config hash. Done when tests pass and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/d2/classtraits.json Barbarian.manaNeed is 1 and the clvl from which the mana belt column and mana drinking start is a per-build data field (default = today's behaviour, Barbarian 6)
- [ ] #2 tests pinning manaNeed 0 are updated and the new rule is tested against Sorceress and Barbarian; the result says whether a melee Barbarian takes mana shrines and drinks mana (SL does)
<!-- AC:END -->
