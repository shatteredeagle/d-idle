---
id: TASK-75478
title: "gswtsl: per-class SoloLeveling gear weights in weights.json"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T01:51:00Z'
labels:
  - bot
  - chore
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75490
priority: medium
ordinal: 69263000
card: "gswtsl"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the gear score weights in internal/gearscore/weights.json are our own starting weights (every number unverified), not SoloLeveling's; decision card sldecision (2026-12-22) says emulate SoloLeveling for every class. Source of SoloLeveling's weights is the local read-only checkout ~/d2d-lab/priorart/Kolbot-SoloPlay (also ~/d2d-lab/priorart/SoloPlay-bh, Core/DynamicTiers.js): libs/SoloPlay/Functions/DynamicTiers.js (generalWeights, casterWeights, meleeWeights, resist weights, skillsWeights; the build-rating branch at buildInfo.caster), libs/SoloPlay/Functions/ItemOverrides.js (equip loop), libs/SoloPlay/Functions/TownOverrides.js, and the per-build libs/SoloPlay/BuildFiles/<class>.<Name>Build.js (caster flag and autoEquipTiers final-gear rules). Do not copy numbers into this card; the worker reads them from those files (GPL-3: ideas and data facts only, no code, per the 2026-12-08 decision). Open input: the repo doc docs/research/sololeveling-deep-read-2026-12-05.md section 2.5 says the per-class difference is only the caster flag plus build-file tier lists; if the worker finds per-class weights beyond that, cite the file and line. Done when: weights.json carries SoloLeveling-derived rows per class (FCR, IAS, leech, block, crushing blow, open wounds, str/dex, magic find, per class role) with the Item and Score fields needed, tests cover two classes, an unknown class errors. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/gearscore/weights.json holds per-class weights taken from the named SoloLeveling files (file and line cited in the doc comment), data only; Item and Score gain the fields needed (FCR, IAS, leech, block, crushing blow, open wounds)
- [ ] #2 Tests cover two classes (build-flexibility rule: the default Sorceress and one other) and an unknown class returns an error naming the class
- [ ] #3 The stale header comment in score.go ('nothing in the bot calls it yet') is corrected
<!-- AC:END -->
