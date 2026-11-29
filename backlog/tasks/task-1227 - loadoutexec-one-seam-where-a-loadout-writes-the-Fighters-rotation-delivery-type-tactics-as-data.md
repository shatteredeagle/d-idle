---
id: TASK-1227
title: 'loadoutexec: one seam where a loadout writes the Fighter''s rotation, delivery-type tactics as data'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T10:10:00Z'
labels:
  - bot
  - feature
  - T0
dependencies:
  - TASK-1226
priority: medium
ordinal: 579000
card: "loadoutexec"
lane: next
ship: on
evidence: "go test ./internal/combat -run TestLoadoutSeamFollowExampleIdentical (every shipped profile, levels 1 to 99: the Fighter's rotation through the seam equals the profile adapter's)"
owns:
  - "internal/combat/slot.go"
  - "internal/combat/slot_test.go"
  - "internal/combat/fighter.go"
  - "internal/combat/aura.go"
  - "internal/combat/expect.go"
  - "internal/loadout/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L2 (executor part) of docs/design/combat-loadout-2026-11-28.md. No editor, API, UI or cmd/d2bot wiring in this card; the provider stays nil in production until the store is wired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Fighter.rotationFor is the one place the three rotation reads go through; nil provider or follow example gives the profile's rotation unchanged
- [ ] #2 Equality test over every profile in profiles.json (Paladin, Sorceress and the others) through the seam
- [ ] #3 Delivery-type default tactics (melee, projectile, nova, ground, trap, pet, self) as a data file; lanes by purpose and observe
- [ ] #4 Unsupported skills (no driver, passive, side-loop shapes) are never compiled and say not supported yet
- [ ] #5 Expectation breaker hook: own and Auto loadouts get mode 2 only when combat.deliveryExpect is at least 1; default 0 unchanged
<!-- AC:END -->
