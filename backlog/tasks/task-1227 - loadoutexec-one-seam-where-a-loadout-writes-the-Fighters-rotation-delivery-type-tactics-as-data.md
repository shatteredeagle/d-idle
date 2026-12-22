---
id: TASK-1227
title: >-
  loadoutexec: one seam where a loadout writes the Fighter's rotation,
  delivery-type tactics as data
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T10:10:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - T0
  - merged-not-verified
milestone: m-6
dependencies:
  - TASK-1226
priority: medium
ordinal: 579000
card: "loadoutexec"
lane: next
ship: on
evidence: "go test ./internal/combat -run TestLoadoutSeamFollowExampleIdentical (every shipped profile, levels 1 to 99: the Fighter's rotation through the seam equals the profile adapter's)"
result: "Offline only, not verified live. Fighter.rotationFor is the one seam for upkeep groups, attack order and aura ladder; Fighter.Loadout (nil in production, no cmd/d2bot wiring yet) and NewLoadout compile the hero file. TestLoadoutSeamFollowExampleIdentical: every shipped profile, levels 1 to 99, equal to the profile adapter; a simulator fight presses the same keys with and without the seam. Own lists order Paladin and Necromancer attacks. Tactics by delivery type are data (internal/loadout/tactics.json: melee, projectile, nova, ground, self, pet, trap; lanes by purpose and observe); no driver, passives, summon, curse and trap loops say not supported yet and are never compiled. Breaker: own and Auto get mode 2 only when combat.deliveryExpect is at least 1 (default 0 unchanged). Logs combat loadout origin=... when the origin changes."
owns:
  - "internal/combat/slot.go"
  - "internal/combat/slot_test.go"
  - "internal/combat/fighter.go"
  - "internal/combat/aura.go"
  - "internal/combat/expect.go"
  - "internal/loadout/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card L2 (executor part) of docs/design/combat-loadout-2026-11-28.md. No editor, API, UI or cmd/d2bot wiring in this card; the provider stays nil in production until the store is wired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fighter.rotationFor is the one place the three rotation reads go through; nil provider or follow example gives the profile's rotation unchanged
- [x] #2 Equality test over every profile in profiles.json (Paladin, Sorceress and the others) through the seam
- [x] #3 Delivery-type default tactics (melee, projectile, nova, ground, trap, pet, self) as a data file; lanes by purpose and observe
- [x] #4 Unsupported skills (no driver, passive, side-loop shapes) are never compiled and say not supported yet
- [x] #5 Expectation breaker hook: own and Auto loadouts get mode 2 only when combat.deliveryExpect is at least 1; default 0 unchanged
<!-- AC:END -->
