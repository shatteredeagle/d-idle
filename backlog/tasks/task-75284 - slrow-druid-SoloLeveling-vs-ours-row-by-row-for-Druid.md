---
id: TASK-75284
title: 'slrow-druid: SoloLeveling vs ours row by row for Druid'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T16:38:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69164000
card: "slrow-druid"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-druid
lane: next
verified: U
result: 'audit written from file reads, not verified live: 81 rows in six groups plus G, 10 top deviations with proposed cards'
evidence: 'read SoloLeveling druid build files, config/Druid.SoloLeveling.js, config/Builds/Druid.Start.js, Functions/{ClassAttackOverrides,PrecastOverrides,DynamicTiers,Globals,MiscOverrides,TownOverrides,Mercenary}.js, Scripts/{den,bloodraven,tristram,countess,andariel}.js, Tools/ToolsThread.js, kolbot core AutoSkill/AutoStat/Attack; our internal/plandata, internal/combat/classdata, internal/env tuning_*, internal/town/chores.go, internal/boss, internal/bot/kitgate.go'
owns:
  - "docs/probes/sololeveling-rowbyrow-druid-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: card fabletrack and the Act 1 class readiness cards (the proposals in the doc become cards). Done when: the doc merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc has the six row groups, TOP DEVIATIONS with proposed cards, and tags V/S/U on every row
<!-- AC:END -->
