---
id: TASK-75216
title: 'necroandygate: Andariel level gate none for the Necromancer as SoloLeveling, with kitLevel'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69129000
card: "necroandygate"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/plandata (actgates)
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 2 (V: Paladin and Sorceress rows are none; the Necromancer row is a provisional 18 that was never measured). Copy of the slecongate18 shape with a two-class test. No measured failure of SoloLeveling behind 18.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: Necromancer row level 1 plus kitLevel; the provisional 18 removed with its V-source named
- [ ] #2 Two-build test: Necromancer and Sorceress rows
- [ ] #3 Config hash step recorded
<!-- AC:END -->
