---
id: TASK-75606
title: 'slprecast: precast on area entry and after town (M23)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:33:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69327000
card: "slprecast"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slprecast
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/combat/skillrows.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.1 B8, M23.
Align: SoloLeveling casts `Precast.doPrecast(true)` before the first fight of every script and after town (TownOverrides.js:144, 195). First read whether our upkeep buffs cast on area entry; add it where they do not (Barbarian shouts, Necromancer Bone Armor).
Done when: read written in the card, gap closed, two-class test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Read of area-entry precast written in the card
- [ ] #2 Gap closed, two-class test
<!-- AC:END -->
