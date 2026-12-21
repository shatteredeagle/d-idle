---
id: TASK-75287
title: 'slrow-amazon: SoloLeveling vs ours row by row for Amazon'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T16:39:00Z'
updated_date: '2026-12-21T16:47:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69164000
card: "slrow-amazon"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-amazon
lane: next
verified: U
owns:
  - "docs/probes/sololeveling-rowbyrow-amazon-2026-12-21.md"
exclusive: []
contracts: []
result: "audit written from file reads, not verified live: 97 rows (A to G), 10 proposed cards"
evidence: "SoloLeveling config/Amazon.SoloLeveling.js, config/Builds/Amazon.Start.js, SoloLeveling/BuildFiles/amazon.*Build.js, SoloLeveling/Functions (ClassAttackOverrides, TownOverrides, MiscOverrides, Globals, Mercenary, DynamicTiers), SoloLeveling/Scripts (andariel, bloodraven, den, countess, tristram), Kolbot core Attacks/Amazon.js, Config.js, Auto/AutoSkill.js, AutoStat.js; ours internal/env tuning, internal/plandata, internal/combat, internal/town, internal/gear, internal/boss, internal/task, data/questboard; python3 replay of the two Amazon build tables"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: card fabletrack and the Act 1 class readiness cards (the proposals in the doc become cards). Done when: the doc merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc has the six row groups, TOP DEVIATIONS with proposed cards, and tags V/S/U on every row
<!-- AC:END -->
