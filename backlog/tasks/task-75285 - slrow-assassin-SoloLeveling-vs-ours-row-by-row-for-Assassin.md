---
id: TASK-75285
title: 'slrow-assassin: SoloLeveling vs ours row by row for Assassin'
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
card: "slrow-assassin"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-assassin
lane: next
verified: U
owns:
  - "docs/probes/sololeveling-rowbyrow-assassin-2026-12-21.md"
exclusive: []
contracts: []
result: "audit written from file reads, not verified live: 72 rows in groups A to G, 10 top deviations, one not-comparable list"
evidence: "files read: SoloLeveling config/Assassin.SoloLeveling.js, config/Builds/Assassin.Start.js and Leveling.js, BuildFiles/assassin.*Build.js, Functions (Globals, Mercenary, MiscOverrides, PrecastOverrides, DynamicTiers, TownOverrides, ClassAttackOverrides), Scripts/andariel.js, den.js, bloodraven.js, kolbot core Attacks/Assassin.js and Auto/AutoSkill.js, AutoStat.js; ours plandata, classdata, env tuning, resource, task/gate.go, boss/encounters.json, leveler; python scripts over the plan tables"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: card fabletrack and the Act 1 class readiness cards (the proposals in the doc become cards). Done when: the doc merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc has the six row groups, TOP DEVIATIONS with proposed cards, and tags V/S/U on every row
<!-- AC:END -->
