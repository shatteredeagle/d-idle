---
id: TASK-1891
title: 'nestfight: no fight inside a retreat walk'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 741891
card: "nestfight"
no_milestone: "neo incident follow-up"
lane: next
verified: U
owns:
  - "internal/combat/nestguard.go"
  - "internal/combat/nestguard_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/crowd.go"
  - "internal/nav/walk.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md. A crowd retreat walk stuck against monsters yields into a nested fight that retreats again; six levels deep the hero made no attack for 12 s (the safety context of 15 s decided the end). Done when: the test reproduces the 6-deep stack on current main and passes with the guard.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A nested Clear or Kill while a fight runs on the same Fighter returns at once (depth never above 1), and the walk started by evade does not yield into a fight
- [ ] #2 Offline test with mem.Fake and a mover whose GoTo calls Yield: first swing within the normal time, Paladin and Sorceress
- [ ] #3 Log line with the fight depth when a nested call is refused
<!-- AC:END -->
