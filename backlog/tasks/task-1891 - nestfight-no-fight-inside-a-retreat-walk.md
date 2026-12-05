---
id: TASK-1891
title: 'nestfight: no fight inside a retreat walk'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T19:40:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 741891
card: "nestfight"
no_milestone: "neo incident follow-up"
lane: next
branch: agent/nestfight
verified: offline
evidence: "TestRetreatWalkDoesNotNestAFight (Paladin and Sorceress, fake clock): old code 8 nested walks and 0 attacks in 12 s, new code 1 and 9; per-package go test -p 1 combat nav input env gclock cmd/d2bot; tools/preflight-local.sh clean on agent/nestfight; lab crowd rows 1600-1603 showed no regression (retreat not triggered); live Neo case unproven"
owns:
  - "internal/combat/nestguard.go"
  - "internal/combat/nestguard_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/crowd.go"
  - "internal/nav/walk.go"
  - "internal/combat/nest.go"
  - "internal/combat/resource.go"
  - "internal/combat/fighter.go"
  - "internal/nav/pursuit.go"
  - "internal/nav/noyield_test.go"
  - "internal/input/noyield.go"
  - "internal/env/tuning_combat.go"
  - "data/seeds/heldout.json"
  - "docs/probes/nest-fight-2026-12-05.md"
  - "docs/probes/nest-fight-2026-12-05.rows.json"
exclusive: []
contracts: []
result: "Verified offline, not live. A crowd retreat step walks bounded: no Yield into a fight (input.WithNoYield, nav ends the walk at the first stuck check), a game-clock deadline of combat.crowdStepSec (3); Clear and Kill are refused inside a retreat walk and beyond two nested fights (logged with depth); any nested fight, and any fight started while a retreat walks, never picks the crowd retreat. Offline repro (internal/combat/nestguard_test.go, Paladin and Sorceress): old code 8 walks deep, 0 attacks in 12 s; new code walk depth 1, no yield, first attack at 2.06 s. Lab crowd rows (Mac lab, seeds 1600-1603, both classes, before and after): identical, but the rows never triggered a crowd retreat, so they show no regression only (docs/probes/nest-fight-2026-12-05.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md. A crowd retreat walk stuck against monsters yields into a nested fight that retreats again; six levels deep the hero made no attack for 12 s (the safety context of 15 s decided the end). Done when: the test reproduces the 6-deep stack on current main and passes with the guard.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Clear or Kill while a retreat step walks, or while two fights run on the same Fighter, returns at once (depth never above 2; the arena rows showed ordinary approach walks yield into one nested fight, so a strict 1 would change normal play); a nested fight never chooses the crowd retreat; the walk started by evade does not yield into a fight
- [x] #2 Offline test with mem.Fake and a mover whose GoTo calls Yield: first swing within the normal time, Paladin and Sorceress
- [x] #3 Log line with the fight depth when a nested call is refused
<!-- AC:END -->
