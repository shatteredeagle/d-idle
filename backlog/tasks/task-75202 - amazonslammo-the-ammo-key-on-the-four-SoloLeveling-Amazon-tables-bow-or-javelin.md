---
id: TASK-75202
title: 'amazonslammo: the ''ammo'' key on the four SoloLeveling Amazon tables (bow or javelin)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69115000
card: "amazonslammo"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/town ./internal/leveler ./cmd/d2bot; live: 'ammo' plan lines on a fresh Amazon"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/build-sololeveling_amazon_start.json"
  - "internal/plandata/build-sololeveling_amazon_leveling.json"
  - "internal/plandata/build-sololeveling_amazon_javazon.json"
  - "internal/plandata/build-sololeveling_amazon_witchyzon.json"
  - "internal/town/ammo_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-amazon-2026-12-20.md section 2.1 and card 1 (V: TableAmmo returns the table's ammo key; the four SoloLeveling Amazon tables carry none, so town never buys the first launcher, never equips the bow or restocks javelins). start and witchyzon get bow, leveling and javazon get javelin, by what each plays. Blocks the first earned Amazon run. Includes the two-build coverage of the Start table (card amazontests of the same doc).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: TableAmmo for each of the four tables returns the key named above
- [ ] #2 Two-build test: SoloLeveling Amazon bow returns bow and the SoloLeveling Paladin table still returns empty
- [ ] #3 Unit (autoallocwire_test.go): {d2.Amazon, sololeveling_amazon_start} is in the two-builds list
- [ ] #4 LIVE (U): earned Amazon logs a bow purchase and equip on the Start table
<!-- AC:END -->
