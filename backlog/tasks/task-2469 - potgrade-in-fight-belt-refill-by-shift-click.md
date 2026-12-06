---
id: TASK-2469
title: 'potgrade: in-fight belt refill, several pack potions per panel visit (combat.fightRefillN)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-06T07:00:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
card: "potgrade"
no_milestone: "follows potsupply finding"
branch: agent/potgrade
lane: next
verified: U
owns:
  - "internal/combat/packdrink.go"
  - "internal/combat/packdrink_test.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "docs/beltfix.md"
  - "docs/probes/potgrade-2026-12-06.md"
  - "data/seeds/heldout.d/potgrade.json"
  - "internal/combat/fighter.go"
  - "docs/probes/potsupply-2026-12-06.md"
  - "data/seeds/heldout.d/potsupply.json"
  - "backlog/tasks/task-2469 - potgrade-in-fight-belt-refill-by-shift-click.md"
evidence: ""
result: "pending measurement"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Barbarian clvl 22 Andariel cell chickens with the belt empty and 8 to 11 potions in the pack; a pack drink costs about 1.2 s of panel time for 12 percent (docs/probes/potsupply-2026-12-06.md). A better grade is not buyable in Act 1 (Akara stocks Minor only, docs/research/akara-potion-stock-2026-12-03.md), so the lever is one panel visit that moves several potions into the belt. Done when: combat.fightRefillN (4) is tested on two classes and measured on Barbarian clvl 22 Andariel and a Paladin clvl 18 cell against an A/A control.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.fightRefillN knob, shift-click refill in the pack drink visit, tests on Amazon and Sorceress
- [ ] #2 Barbarian clvl 22 and Paladin clvl 18 cells measured, 8 seeds, A/A control, writes after start 0
<!-- AC:END -->
