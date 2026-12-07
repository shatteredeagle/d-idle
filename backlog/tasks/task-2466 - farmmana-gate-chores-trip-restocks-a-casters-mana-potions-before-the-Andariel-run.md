---
id: TASK-2466
title: >-
  farmmana: gate chores trip restocks a caster's mana potions before the
  Andariel run
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T06:34:00Z'
updated_date: '2026-12-07T21:46:00Z'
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
verified: offline
owns:
  - "internal/task/steps.go"
  - "internal/task/gate.go"
  - "internal/task/gatechores_test.go"
  - "data/seeds/heldout.d/farmmana.json"
  - "docs/probes/farmmana-2026-12-06.md"
result: "gate chores step and plain chores step now run for a caster short of mana (unit tests, Sorceress and Necromancer vs Paladin). Verified in the arena on the Windows lab: Sorceress clvl 18 from town 11 of 12 kills, 0 never started, writes after start 0 (ctl farmSchedule 0: 12 of 12; main before: 5 of 12, 7 never started). Seed 4602 missed on a nav fault, not mana."
exclusive: []
contracts: []
evidence: "merged to origin/main in ad7a62c52 (agent/farmmana); internal/task/gatechores_test.go; docs/probes/farmmana-2026-12-06.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the farm band spends a caster's mana potions and the gate's chores step only ran for healing, so the Andariel quest parked at 2 mana potions < 3 (regress1: 5 of 12 kills, 7 never started). Done when: Sorceress clvl 18 Andariel from town, 12 seeds, fixed vs farmSchedule=0 on one host.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gate chores step runs for a caster short of mana potions (two classes tested)
- [x] #2 12-seed arena run fixed vs farmSchedule=0, same host, writes after start 0
<!-- AC:END -->
