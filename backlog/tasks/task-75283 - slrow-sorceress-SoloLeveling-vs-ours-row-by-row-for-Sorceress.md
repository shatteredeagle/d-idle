---
id: TASK-75283
title: 'slrow-sorceress: SoloLeveling vs ours row by row for Sorceress'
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
card: "slrow-sorceress"
no_milestone: "SoloLeveling alignment audits (owner order 2026-12-21)"
branch: agent/slrow-sorceress
lane: next
verified: U
result: "audit written from file reads, not verified live: 109 rows in groups A to G, 10 top deviations with proposed cards"
evidence: "files read: SoloLeveling config/Sorceress.SoloLeveling.js, config/Builds/Sorceress.Start.js, BuildFiles, Functions/{Globals,ClassAttackOverrides,MiscOverrides,TownOverrides,Mercenary,PatherOverrides,DynamicTiers}.js, Scripts/{den,bloodraven,tristram,countess,andariel}.js, kolbot core Auto/*.js; ours internal/{leveler,plandata,combat,boss,env,resource,town,bot,d2} and data/campaign; see the Files read section of the doc"
owns:
  - "docs/probes/sololeveling-rowbyrow-sorceress-2026-12-21.md"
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
