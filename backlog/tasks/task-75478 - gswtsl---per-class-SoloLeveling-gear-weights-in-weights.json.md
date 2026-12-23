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
dependencies: []
priority: medium
ordinal: 69263000
card: "gswtsl"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'merged, not verified live: weights.json now holds SoloLeveling per-class (caster flag, Assassin FCR/IAS override) and per-build rows from Kolbot-SoloPlay DynamicTiers.js, every number cited in internal/gearscore/SOURCES.md. Mapped (V): all 7 classes, 29 build ids. U: merc row, FRW always counted, belt column = 4 x 1.55, weapon base damage via AvgDamage, key skills 75, CTC/charged/final-gear/secondary not mapped. The leveler adapter still fills only life, mana, defense, resist, damage, belt, so FCR/IAS/leech/skills terms are inert until lane-bot extends internal/leveler/gearscore.go; Casters now weigh weapon base damage 0. Signature unchanged (Hero.Build optional).'
lane: next
verified: U
evidence: 'go test -p 1 ./internal/gearscore/ ./internal/questboard/; tools/preflight-local.sh'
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
- [x] #1 internal/gearscore/weights.json holds per-class weights taken from the named SoloLeveling files (file and line cited in the doc comment), data only; Item and Score gain the fields needed (FCR, IAS, leech, block, crushing blow, open wounds)
- [x] #2 Tests cover two classes (build-flexibility rule: the default Sorceress and one other) and an unknown class returns an error naming the class
- [x] #3 The stale header comment in score.go ('nothing in the bot calls it yet') is corrected
<!-- AC:END -->
