---
id: TASK-75210
title: 'barbgate: Barbarian Andariel gate row from SoloLeveling (replace the PROVISIONAL row)'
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
ordinal: 69123000
card: "barbgate"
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
Source: docs/probes/act1-ready-barbarian-2026-12-20.md card 7 and the PROVISIONAL tag in actgates.json (V). SoloLeveling andariel.js has no level, life or merc gate; same shape as the Paladin and Sorceress rows (level 1, kitLevel, potions). No measured failure of SoloLeveling behind the provisional numbers. Replace with the earned result only after barbrecert has numbers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: the Barbarian row matches the SoloLeveling-aligned shape; the PROVISIONAL tag removed with the V-source named
- [ ] #2 Two-build test: Barbarian, Paladin and Sorceress rows compared in one table test
- [ ] #3 Config hash step recorded (land with barbband)
<!-- AC:END -->
