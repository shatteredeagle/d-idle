---
id: TASK-75596
title: 'slpaldrink: Paladin SL drink row 75/55 and Sorceress rejuv 50 (M9)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:27:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75336
priority: medium
ordinal: 69317000
card: "slpaldrink"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slpaldrink
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/drinkrule.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S1, M9.
Align: `drink {lifePct 75, manaPct 55}` on the five Paladin profiles (today 55 / 25 from knobs) and a `rejuvPct` field on `DrinkRule`, Sorceress 50 (today 40). Config card: goes alone.
Done when: both rows in profiles.json, test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin and Sorceress drink rows at SoloLeveling values, two-class test
<!-- AC:END -->
