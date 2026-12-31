---
id: TASK-75595
title: 'paldoor: Paladin door potion check equals SoloLeveling (none) (M5)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:27:00Z'
updated_date: '2026-12-25T16:56:00Z'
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
result: "merged, not verified live: SoloLeveling alignment. Paladin Andariel row pullMinPotions 6 -> 1 in internal/boss/encounters.json (data; equals the board gate potions 1 and SoloLeveling, which has no door potion check). The palrepl Earned read (pin ff797a3a55, writes 0: Andariel killed on 5 of 5 fresh Paladin seeds, 4 GREEN) ran at 6, so it shows the shipped config works, not that 1 works; the lab proof is a Paladin pair at 1 vs 6 later (lane-lab). Two-class test in internal/boss (paladin, sorceress, necromancer, amazon, assassin, druid). effcfg --app hash unchanged 2f84cfaac2d4."
verified: U
evidence: "go test -short -p 1 ./internal/boss ./cmd/d2bot ok; go run ./cmd/effcfg --app hash 2f84cfaac2d4 before and after; tools/preflight-local.sh clean"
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
- [x] #1 Paladin `pullMinPotions` equals SoloLeveling, two-class test
<!-- AC:END -->
