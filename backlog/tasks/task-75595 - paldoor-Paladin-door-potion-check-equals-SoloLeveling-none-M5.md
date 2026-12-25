---
id: TASK-75595
title: 'paldoor: Paladin door potion check equals SoloLeveling (none) (M5)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:27:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75299
priority: medium
ordinal: 69316000
card: "paldoor"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/paldoor
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/lines_test.go"
  - "internal/boss/encclass_test.go"
  - "internal/boss/yield_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S6, M5.
Align: SoloLeveling has no door potion check; our Paladin row has `pullMinPotions` 6 (the Paladin earned kills ran with 6, so this waits for the palrepl replication). Sorceress and Necromancer rows are the open cards sorcdoor and necrodoor.
Done when: Paladin row at SoloLeveling's value, test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin `pullMinPotions` equals SoloLeveling, two-class test
<!-- AC:END -->
