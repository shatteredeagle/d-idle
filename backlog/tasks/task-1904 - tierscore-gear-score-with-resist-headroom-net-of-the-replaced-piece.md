---
id: TASK-1904
title: 'tierscore: gear score with resist headroom net of the replaced piece (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 763000
card: "tierscore"
no_milestone: "follows sololeveling research"
branch: agent/tierscore
lane: later
verified: U
result: ""
owns:
  - "internal/gearscore/score.go"
  - "internal/gearscore/score_test.go"
  - "internal/gearscore/weights.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling scores resist only up to the cap minus what the hero has after removing the piece in that slot (Functions/DynamicTiers.js lines 205-260). That answers "how we measure one piece of gear against another" for the advisor and the later Gear Sets unlock (docs/gear-policy.md, player decides). Done when: a pure scoring function with per class weight data exists. Bugs to avoid: the overwritten bonus (lines 189-190) and the fixed 175 cap. Weights are ours, from our own tiers, not copied.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pure function score(item, hero, slot, weights) with weights as data
- [ ] #2 a capped resist scores zero for a second ring, a replacement scores its net (fixtures, 10 per class)
- [ ] #3 two classes (Paladin, Sorceress)
<!-- AC:END -->
