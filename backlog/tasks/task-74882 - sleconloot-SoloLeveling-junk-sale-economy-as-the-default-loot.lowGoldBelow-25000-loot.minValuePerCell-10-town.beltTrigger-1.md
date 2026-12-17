---
id: TASK-74882
title: 'sleconloot: SoloLeveling junk-sale economy as the default (loot.lowGoldBelow 25000, loot.minValuePerCell 10, town.beltTrigger 1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68961000
card: "sleconloot"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleconloot
lane: now
epic: epic-slecon
verified: U
partial: true
partial_reason: "card-only branch: the work is not started, this branch only files the card (owner priority 1, 2026-12-17)"
owns:
  - "internal/loot/pickup.go"
  - "internal/env/tuning_loot.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable rows 1 and 2. Tonight's arm C (12-18 drain) runs these as env knobs; flip the defaults ON when arm C shows the hero stays solvent (gold at end, merc alive, potions) or immediately if the owner says so. Evidence in the drain dir night-2026-12-18.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 defaults match SoloLeveling (PickitOverrides.js:103-117, config Sorceress.SoloLeveling.js:72) for the low-gold sell-junk rule, town.beltTrigger on; two-build test; night arm C result cited
<!-- AC:END -->
