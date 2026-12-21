---
id: TASK-75204
title: 'amazongate: Amazon row in the Andariel gate (SoloLeveling has no level gate)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75203
priority: medium
ordinal: 69117000
card: "amazongate"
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
Source: docs/probes/act1-ready-amazon-2026-12-20.md card 3 (V: Paladin and Sorceress rows are level 1, kitLevel 18, potions 1, torso false; Amazon has no row). Copy the Sorceress numbers so a recert row compares like with like. Whether requiresRetreat applies is an owner call (Paladin has it, Sorceress not): default to the Sorceress shape, say so in the result. SoloLeveling andariel.js has no life, merc or resist check before Andariel; no measured failure of SoloLeveling.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: Amazon row level 1, kitLevel 18, potions 1, torso false; actgates_test updated
- [ ] #2 Two-build test: Amazon and Sorceress rows identical in shape, Paladin unchanged
- [ ] #3 Config hash moved with the batch of amazonband (same hash step, land them together)
<!-- AC:END -->
