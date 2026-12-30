---
id: TASK-76198
title: 'barbswarm: Barbarian melee vs swarms, potion tier when Akara stocks only Minor, merc revive policy'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T20:45:00Z'
labels:
  - bot
  - bug
  - lane-hero
milestone: m-17
dependencies: []
priority: high
ordinal: 69536000
card: "barbswarm"
serves: "bot-pilot"
branch: agent/barbswarm
lane: next
verified: U
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/fight.go"
  - "internal/combat/mercfield.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/barbswarm_test.go"
  - "docs/barbswarm.md"
exclusive: []
contracts: []
partial: true
partial_reason: "phase 1 only: the cause is mostly bot-lane (act gate, reflex drink, merc revive policy) and economy; the only in-owns lever (barbarian crowdPortalPct) is unproven offline, so no code was written"
result: "Phase 1 done, docs/barbswarm.md: anim_lock idle is not the discriminator (all classes idle 44 to 70 percent); cause is a power/gold deficit plus the act gate sending a clvl 6 to 19 barbarian into Catacombs L4 and Andariel's adds. Phase 2 not started; not verified live."
evidence: "zstdcat/jq over exp-g1-bar-andretreat-74d6d90213 seeds 129494/96/97, exp-g1-necro-andretreat-5abf9befd2, exp-g1-pal-2026-12-27; commit in branch agent/barbswarm"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barb FAIL pin 74d6d90213 row level.fresh-andariel-bar-b: seeds 129494/96/97 never kill Andariel (kills 0, anim_lock idle 88%, Akara Minor only, merc dead never revived). Study first, no code until cause confirmed on 129496/97. Bot-lane gate card filed separately.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause confirmed first on seeds 129496 and 129497 and Necro/Paladin sampled properly (docs only, before code)
- [ ] #2 Barbarian melee does not idle on anim_lock against swarms; potion tier/refill and merc revive policy fixed; two-build test (Barbarian + one other)
<!-- AC:END -->
