---
id: TASK-75480
title: "gstiers: data/gearTiers assassin.json and druid.json from SoloLeveling data"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T01:53:00Z'
labels:
  - bot
  - chore
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75477
priority: medium
ordinal: 69265000
card: "gstiers"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "data/gearTiers/assassin.json"
  - "data/gearTiers/druid.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: data/gearTiers has amazon, barbarian, necromancer, paladin and sorceress only, so equip ignores tiers for Assassin and Druid. Source: the per-build autoEquipTiers lists in ~/d2d-lab/priorart/Kolbot-SoloPlay (also ~/d2d-lab/priorart/SoloPlay-bh, Core/DynamicTiers.js), libs/SoloPlay/BuildFiles/assassin.*Build.js and druid.*Build.js; no numbers copied here. Done when: both files exist in the same schema as the others and the gearTiers loader test covers them. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 data/gearTiers/assassin.json and druid.json exist in the schema of the other classes, derived from the named SoloLeveling build files
- [ ] #2 The gearTiers test lists all seven classes
<!-- AC:END -->
