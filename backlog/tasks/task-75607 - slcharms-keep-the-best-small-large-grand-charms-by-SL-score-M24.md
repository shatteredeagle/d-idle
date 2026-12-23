---
id: TASK-75607
title: 'slcharms: keep the best small, large, grand charms by SL score (M24)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:33:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75478
priority: medium
ordinal: 69328000
card: "slcharms"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slcharms
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/gearscore/charms.go"
  - "internal/gearscore/weights.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G7, M24.
Align: carry and score charms (`Item.autoEquipCharms`, sort rules Globals.js:146-154); design doc docs/design/charm-management-2026-11-27.md exists. Today no charm path in leveler or gearscore.
Done when: charm score data plus test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Charm scoring with SL weights, two-class test
<!-- AC:END -->
