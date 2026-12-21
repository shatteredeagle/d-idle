---
id: TASK-75206
title: 'assassinmana: flag the SoloLeveling Assassin Start table mana_heavy (belt hp,hp,mp,mp) and add the clvl 2/6/12/18/24 band and agreement test'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69119000
card: "assassinmana"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/agency ./internal/plandata; live: 'town budget' buys mana potions on the Assassin"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/build-sololeveling_assassin_start.json"
  - "internal/agency/testdata/agreement.json"
  - "internal/combat/assassinband_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-assassin-2026-12-20.md cards 2 and 3 (V: the SoloLeveling belt is two hp, two mp; Fire Blast and traps go unfed otherwise). Scope the flag to the table, not the class trait. Includes the plan-versus-profile agreement fixtures at clvl 2, 6, 12, 18, 24 so a gap shows before an earned night. The config_hash file moves if the gate reads it (novaband did).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: belt plan from the table is hp,hp,mp,mp and excursions carry mana potions
- [ ] #2 Unit: band test at clvl 2, 6, 12, 18, 24 and agreement fixtures; two-build test with the Sorceress nova table unchanged
- [ ] #3 LIVE (U): earned Assassin shows mana potions bought and drunk
<!-- AC:END -->
