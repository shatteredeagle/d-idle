---
id: TASK-75213
title: 'druidandygate: Druid row in the Andariel gate at level 1 (SoloLeveling has no level gate)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69126000
card: "druidandygate"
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
Source: docs/probes/act1-ready-druid-2026-12-20.md card 2 (V: only Paladin and Sorceress have rows). Same shape and kitLevel field as the accepted rows; no new owner decision (follow SoloLeveling). No measured failure of SoloLeveling behind a Druid level gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: Druid row level 1 with kitLevel, potions as the Sorceress row
- [ ] #2 Two-build test: Druid and Sorceress
- [ ] #3 Config hash step recorded
<!-- AC:END -->
