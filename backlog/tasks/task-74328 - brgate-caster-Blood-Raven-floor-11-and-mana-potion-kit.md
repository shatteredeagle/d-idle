---
id: TASK-74328
title: 'brgate: caster Blood Raven floor 11 and mana-potion kit'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T16:41:00Z'
updated_date: '2026-12-15T21:19:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 68723000
card: "brgate"
branch: agent/brgate
lane: next
verified: offline
evidence: "closed obsolete 2026-12-20 (backlog cleanup verify6): superseded: boss.brCasterLevel and boss.brManaPotions defaults are back at 6 and 0 in internal/task/gate.go; the Sorceress Blood Raven gate is now a class row (commits a2dc888efa sleconkit, 04c8ac067d sleckit)"
owns:
  - "internal/task/gate.go"
  - "internal/task/gate_test.go"
  - "internal/env/tuning_boss.go"
  - "docs/knobs.md"
  - "internal/bot/broke_test.go"
exclusive: []
contracts: []
result: "obsolete: superseded: boss.brCasterLevel and boss.brManaPotions defaults are back at 6 and 0 in internal/task/gate.go; the Sorceress Blood Raven gate is now a class row (commits a2dc888efa sleconkit, 04c8ac067d sleckit). Original result: HELD, offline only, not verified live. boss.brCasterLevel 9 -> 11 and boss.brManaPotions 2 -> 4 (defaults in internal/task/gate.go and internal/env/tuning_boss.go; knob is per Caster flag so Paladin keeps floor 8 and needs no mana potions). Not per merc state: the floor applies to every caster."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Caster Blood Raven floor 11 and mana potions 4, Paladin unchanged (tests fail on old code)
<!-- AC:END -->
