---
id: TASK-75286
title: 'slrow-paladin: SoloLeveling vs ours row by row for Paladin'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T16:39:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69164000
card: "slrow-paladin"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-paladin
lane: next
verified: U
result: "audit written from file reads, not verified live: 95 table rows (A to G) plus a 24-row level-by-level build table, 10 TOP DEVIATIONS with proposed cards"
evidence: "files read: SoloLeveling config/Paladin.SoloLeveling.js, Builds/Paladin.Start.js and Leveling.js, BuildFiles paladin.*, Functions Globals/Mercenary/MiscOverrides/TownOverrides/ClassAttackOverrides/DynamicTiers, Scripts andariel/den/bloodraven/tristram/countess, Tools ToolsThread/TownChicken, kolbot core Auto/Attacks/Pather/Town/Me; ours listed at the end of the doc"
owns:
  - "docs/probes/sololeveling-rowbyrow-paladin-2026-12-21.md"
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
