---
id: TASK-2463
title: 'potsupply: drink a pack potion in a fight when the belt has none (combat.packDrinkPct)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-06T05:00:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
card: "potsupply"
no_milestone: "follows barbarianfull finding"
branch: agent/potsupply
lane: next
verified: U
owns:
  - "internal/combat/packdrink.go"
  - "internal/combat/packdrink_test.go"
  - "internal/combat/fighter.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "docs/beltfix.md"
  - "docs/probes/potsupply-2026-12-06.md"
  - "data/seeds/heldout.d/potsupply.json"
evidence: ""
result: "TODO"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Barbarian clvl 22 Andariel cell chickens 19 of 23 times on Catacombs 4 with belt hp=0 and 8 to 11 potions in the pack (docs/probes/barbarian-andariel-2026-12-05.md). The pack drink only ran under combat.drinkRejuvPct (35), a window a crowd crosses in one tick, and the chicken line is 25. Done when: the pack drink window is the knob combat.packDrinkPct (default 55), tested on two classes, and the Barbarian clvl 22 cell is measured against an A/A control.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.packDrinkPct knob, pack drink window, tests on Amazon and Sorceress
- [ ] #2 Barbarian clvl 22 and Paladin clvl 18 cells measured, 8 seeds, A/A control, writes after start 0
<!-- AC:END -->
