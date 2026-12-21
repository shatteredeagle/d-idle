---
id: TASK-75209
title: 'barbbelt: Barbarian belt plan with a mana column from clvl 6 (SoloLeveling hp hp hp mp, hp hp mp mp from 24)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:13:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75208
priority: medium
ordinal: 69122000
card: "barbbelt"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/resource ./internal/plandata; live: mana potions in the Barbarian town budget"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/resource/potion.go"
  - "internal/resource/potion_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-barbarian-2026-12-20.md check (d) and card 5. Prefer a data row (table-keyed belt plan) over a ManaNeed change in Go; the Go touch is allowed only if the data cannot express it. Frenzy and Double Swing cost mana; the SoloLeveling belt carries a mana column. Not class-global: scope to the build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: belt layout hp hp hp mp from clvl 6 and hp hp mp mp from 24 from the table data
- [ ] #2 Two-build test: Barbarian and Sorceress (hp,hp,mp,mp unchanged)
- [ ] #3 LIVE (U): Barbarian town budget buys mana potions
<!-- AC:END -->
