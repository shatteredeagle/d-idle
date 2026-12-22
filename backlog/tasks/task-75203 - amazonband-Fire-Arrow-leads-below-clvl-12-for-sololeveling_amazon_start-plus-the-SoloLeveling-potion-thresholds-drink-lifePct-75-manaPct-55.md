---
id: TASK-75203
title: 'amazonband: Fire Arrow leads below clvl 12 for sololeveling_amazon_start, plus the SoloLeveling potion thresholds (drink lifePct 75, manaPct 55)'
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
  - TASK-75315
priority: high
ordinal: 69116000
card: "amazonband"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat; golden tablerotations; live: 'cast Fire Arrow' below clvl 12"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-sololeveling_amazon_start.json"
  - "internal/combat/amazonband_test.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-amazon-2026-12-20.md cards 2 and 4 (V: SoloLeveling AttackSkill 7 until clvl 12, Amazon.SoloLeveling.js:102-104 drink 75 and 55). New build keyed profile amazon/start (Fire Arrow, Magic Arrow, Attack below 12; Exploding Arrow from 12 unchanged); bow_normal30 stays unchanged (the Sorceress did the same with lightning_nova, commit ea59fa2922, and novaband TASK-75179 is the test pattern). The drink row clamps at the knob drinkManaPct max 65. Merges the amazondrink card because both edit profiles.json (one hash move). Mana pressure from Exploding Arrow is the watch item (U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: band test (novaband pattern) at clvl 2, 6, 11, 12, 18: attack skill per level equals the SoloLeveling order
- [ ] #2 Two-build test: Amazon start and Amazon bow_normal30 (unchanged rotations) plus the Sorceress nova band untouched
- [ ] #3 Unit: drink thresholds read from the profile next to drinkrule_test.go; golden tablerotations updated
- [ ] #4 LIVE (U): earned Amazon logs Fire Arrow below 12 and drink lines at the thresholds
<!-- AC:END -->
