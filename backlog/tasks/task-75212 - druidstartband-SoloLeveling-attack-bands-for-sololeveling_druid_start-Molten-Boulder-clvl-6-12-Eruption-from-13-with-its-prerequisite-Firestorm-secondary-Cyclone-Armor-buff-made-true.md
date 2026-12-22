---
id: TASK-75212
title: 'druidstartband: SoloLeveling attack bands for sololeveling_druid_start (Molten Boulder clvl 6-12, Eruption from 13 with its prerequisite, Firestorm secondary), Cyclone Armor buff made true'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75208
priority: high
ordinal: 69125000
card: "druidstartband"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/agency ./internal/plandata; live: 'cast Molten Boulder' clvl 6-12"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-sololeveling_druid_start.json"
  - "internal/combat/druidstartband_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-druid-2026-12-20.md cards 1, 4 and 6 (V: the plan buys Molten Boulder at 6-7 and Eruption late, the profile leads with Firestorm; the fire profile casts Cyclone Armor). New profile id (fire_sl) pointed at by the table's combat key, test like novaband_test.go; drop the Cyclone Armor buff or gate it on skill learned. Includes the offline check that every sololeveling_druid_* table loads and its combat profile exists (druidslplan).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: band per clvl 1-30 equals the SoloLeveling attack; Cyclone Armor only when learned
- [ ] #2 Two-build test: Druid SL start and Druid default fire unchanged, plus Sorceress nova untouched
- [ ] #3 Unit: every sololeveling_druid_* table loads and its combat profile exists
- [ ] #4 LIVE (U): earned Druid casts Molten Boulder from clvl 6
<!-- AC:END -->
