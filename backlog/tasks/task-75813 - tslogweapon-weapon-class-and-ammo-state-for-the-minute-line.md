---
id: TASK-75813
title: 'tslogweapon: weapon class and ammo state for the minute line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69388000
card: "tslogweapon"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tslogweapon
lane: next
ship: on
evidence: minute line carries weapon class and ammo (see tslogminute)
verified: U
owns:
  - "internal/combat/weaponstate.go"
  - "internal/combat/weaponstate_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 5, hero part (section 2 rows 3, 7). Supply a small pure function returning the worn weapon class and the ammo count (quiver) for the observer to put on the minute line, so a launcher without ammo is visible before it is a problem. Hero lane owns the data; internal/bot/observe.go is wired by card tslogminute (bot lane), which is a bot-lane path, not hero. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Function returns weapon class and ammo count (UNKNOWN when the item data is absent, never a guess)
- [ ] #2 Test against two classes (Amazon bow with ammo 0 and a melee class with no ammo), per the two-build rule
- [ ] #3 go vet and go test ./internal/combat pass (per package, -p 1)
<!-- AC:END -->
