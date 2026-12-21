---
id: TASK-75282
title: 'slrow-necromancer: SoloLeveling vs ours row by row for Necromancer'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T16:37:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69164000
card: "slrow-necromancer"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-necromancer
lane: next
verified: U
result: "audit written from file reads, not verified live: 69 comparison rows in groups A to G plus a 24-level build table, 10 ranked deviations with proposed cards"
evidence: "read: SoloLeveling config/Necromancer.SoloLeveling.js, config/Builds/Necromancer.Start.js, BuildFiles/necromancer.StartBuild.js, Functions ClassAttackOverrides/Globals/MiscOverrides/Mercenary/DynamicTiers, Scripts den/bloodraven/andariel, kolbot core SkillData.js; ours internal/plandata, internal/combat, internal/env, internal/d2/classtraits.json, internal/boss/encounters.json"
owns:
  - "docs/probes/sololeveling-rowbyrow-necromancer-2026-12-21.md"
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
