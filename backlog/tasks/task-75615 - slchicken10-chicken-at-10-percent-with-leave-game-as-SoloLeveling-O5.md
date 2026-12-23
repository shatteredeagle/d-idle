---
id: TASK-75615
title: 'slchicken10: chicken at 10 percent with leave-game as SoloLeveling (O5)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:37:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69336000
card: "slchicken10"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slchicken10
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/env/tuning_combat.go"
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 4 O5, S2.
Owner decision 2026-12-23 item 4: the E items now ALIGN. Chicken 10 percent and leave the game (SoloLeveling) instead of 25 / 30 with a softcore reflex (`docs/knobs.md` combat chicken rows). Config card: goes alone.
Done when: default per SoloLeveling, two-class test. Recheck the idle-product consequence in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Chicken default 10 with leave-game, two-class test
<!-- AC:END -->
