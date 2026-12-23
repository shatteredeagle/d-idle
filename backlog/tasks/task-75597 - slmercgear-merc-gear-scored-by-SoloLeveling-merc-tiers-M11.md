---
id: TASK-75597
title: 'slmercgear: merc gear scored by SoloLeveling merc tiers (M11)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:28:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75478
priority: medium
ordinal: 69318000
card: "slmercgear"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercgear
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/merc/gear.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G6, M11.
Align: replace the "U judgments" in `internal/merc/gear.go` with SoloLeveling's merc tier weights (`Item.autoEquipMerc`). The Amazon run's merc died 10 times (amazonboss2 finding 7).
Done when: data plus test on two merc types.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Merc items scored with SL merc weights, test on two merc types
<!-- AC:END -->
