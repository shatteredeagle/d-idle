---
id: TASK-75288
title: 'slrow-barbarian: SoloLeveling vs ours row by row for Barbarian'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T16:41:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69164000
card: "slrow-barbarian"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-barbarian
lane: next
verified: U
result: "Audit written from file reads, not verified live: 98 rows in groups A to G, 10 ranked deviations with proposed cards, NOT COMPARABLE list. Top three: the Barbarian Andariel row is still the pre-SoloLeveling kit row (clvl 16, two weapons, 260 life), no policy provides the second weapon Double Swing and Frenzy need, build and profile disagree on the main attack."
evidence: "SoloLeveling config/Builds/Barbarian.Start.js, config/Barbarian.SoloLeveling.js, BuildFiles/barbarian.StartBuild.js, Functions/{Globals,ClassAttackOverrides,TownOverrides,MiscOverrides,Mercenary,ItemOverrides,DynamicTiers}.js, Scripts/{den,bloodraven,tristram,countess,andariel}.js, Tools/{ToolsThread,TownChicken}.js; stock Kolbot core/Auto/{AutoSkill,AutoStat,AutoBuild}.js, core/Town.js; our internal/plandata, internal/combat/classdata, internal/resource, internal/env tuning, internal/boss/encounters.json; allocator replay on Skills.txt (no code kept)."
owns:
  - "docs/probes/sololeveling-rowbyrow-barbarian-2026-12-21.md"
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
