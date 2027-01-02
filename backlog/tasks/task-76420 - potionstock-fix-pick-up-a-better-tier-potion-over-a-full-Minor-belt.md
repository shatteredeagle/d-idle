---
id: TASK-76420
title: 'potionstock-fix: pick up a better-tier potion over a full Minor belt'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T16:52:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69611000
card: "potionstock-fix"
serves: "player:hero keeps the best potions it finds"
no_milestone: "hero lane fix from the potionstock research"
branch: agent/potionstock-fix
lane: next
verify_by:
  - "unit-only"
verified: offline
result: 'merged, not verified live: packTarget counts pack potions of the found tier or better, so a better potion is picked up over a pack full of worse ones; equal or worse still skipped. No new knob (0 before, 0 after).'
evidence: 'go test -p 1 ./internal/loot TestBetterTierPotionPickedUpOverFullMinorBelt (Sorceress + Barbarian); fails on base, passes now'
owns:
  - "internal/loot/potionplan.go"
  - "internal/loot/lootskip_test.go"
  - "internal/loot/fixpickup_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 17:27'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: G1 att5 253 Found Light Healing, skips hp2 94 / mp2 150 (docs/research/potionstock.md on agent/potionstock). Rule: internal/loot/potionplan.go packTarget. No new knob (0 before, 0 after).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pickup pack target counts only potions of the found tier or better
- [x] #2 Test: full Minor belt, better tier picked up, equal and worse skipped, Sorceress and Barbarian
<!-- AC:END -->
