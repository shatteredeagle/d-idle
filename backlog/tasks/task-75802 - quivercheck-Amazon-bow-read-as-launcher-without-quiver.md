---
id: TASK-75802
title: 'quivercheck: Amazon bow read as launcher without quiver'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T17:43:00Z'
updated_date: '2026-12-25T18:55:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69382000
card: "quivercheck"
no_milestone: "class-survival study 2026-12-24, coordinator go"
branch: agent/quivercheck
lane: next
ship: on
evidence: "log: 'combat weapon problem ... launcher without quiver' count 0 in an Amazon arm; town tests TestAmmoReservesArrowMoney, TestBowTripAtGold"
result: 'merged, not verified live. Quiver read was not the bug; causes were a bow bought without arrow money and a bow worn without ammo. Sell guard (launcherToWear) has no discriminating offline test (rig sells nothing), U. Proof plan: an Amazon arm after the fix shows launcher without quiver count 0.'
verified: U
owns:
  - "internal/town/ammo.go"
  - "internal/town/shop.go"
  - "internal/town/ammo_test.go"
  - "internal/combat/gearcheck_test.go"
  - "internal/town/gearplayer_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seeds 6718/6719: bow bought with 69 gold left, Arrows 81 never affordable; launcher worn without ammo logs 'launcher without quiver'. Quiver read is correct (V: worn set shows quiver, ammo-low trips fire). Proof plan: an Amazon arm after the fix shows 'launcher without quiver' count 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bow Amazon never buys a launcher without gold for its arrows (reserveForAmmo, wantsBow gate)
- [x] #2 A bow is worn only when its ammo is in the pack
- [x] #3 A pack launcher the bow path still has to wear is not sold
- [x] #4 Two-class tests (Amazon/Sorceress) in internal/town and internal/combat
<!-- AC:END -->
