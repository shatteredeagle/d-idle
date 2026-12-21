---
id: TASK-75219
title: 'necromerc: drop mercEarlyRogue for Normal (free Rogue after Blood Raven as SoloLeveling), keep an A/B arm'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies:
  - TASK-75218
priority: low
ordinal: 69132000
card: "necromerc"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/merc ./internal/d2
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/d2/classtraits.json"
  - "internal/merc/policy_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 7 and docs/probes/act1-ready-druid-2026-12-20.md card 5 (V: SoloLeveling takes the free Rogue after Blood Raven; classtraits.json has mercEarlyRogue true for Necromancer and Druid). Follow SoloLeveling unless an earned arm shows the paid Rogue helps; this card makes the paid Rogue the named A/B arm, not the default. Druid per-build merc aura (Blessed Aim, mercDiff 0) is the same data field: read the research answer in docs/classes/druid-gap-2026-11-28.md first. Decision from the owner not needed (standing rule).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: Necromancer and Druid Normal policy resolves to the free Rogue; the A/B arm key keeps the paid Rogue
- [ ] #2 Two-build test: Necromancer and Sorceress policy
- [ ] #3 LIVE (U): earned Necromancer logs the free Rogue hire after Blood Raven
<!-- AC:END -->
