---
id: TASK-2465
title: 'farmmana: gate chores trip restocks a caster''s mana potions before the Andariel run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-06T06:34:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 2421000
card: "farmmana"
no_milestone: "regression fix of regress1"
branch: agent/farmmana
lane: next
verified: U
owns:
  - "internal/task/steps.go"
  - "internal/task/gate.go"
  - "internal/task/gatechores_test.go"
  - "data/seeds/heldout.d/farmmana.json"
  - "docs/probes/farmmana-2026-12-06.md"
result: "gate chores step now runs for a caster short of the gate mana potions (unit test, Sorceress and Necromancer vs Paladin). NOT verified live: the 12-seed arm run was refused by every lab, see docs/probes/farmmana-2026-12-06.md; no kill counts claimed."
partial: true
partial_reason: "arena run pending, labs busy"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the farm band spends a caster's mana potions and the gate's chores step only ran for healing, so the Andariel quest parked at 2 mana potions < 3 (regress1: 5 of 12 kills, 7 never started). Done when: Sorceress clvl 18 Andariel from town, 12 seeds, fixed vs farmSchedule=0 on one host.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gate chores step runs for a caster short of mana potions (two classes tested)
- [ ] #2 12-seed arena run fixed vs farmSchedule=0, same host, writes after start 0
<!-- AC:END -->
