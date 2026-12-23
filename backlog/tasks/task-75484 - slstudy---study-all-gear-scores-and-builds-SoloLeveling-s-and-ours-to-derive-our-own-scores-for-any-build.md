---
id: TASK-75484
title: "slstudy: study all gear scores and builds, SoloLeveling's and ours, to derive our own scores for any build"
status: Proposed
assignee:
  - user
created_date: '2026-12-23T01:57:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75478
  - TASK-75483
  - TASK-75481
  - TASK-75482
priority: medium
ordinal: 69269000
card: "slstudy"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "docs/research/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after the align cards (gswtsl, slbuildsdata, slbuildsrows, gsrows) are on main, learn from SoloLeveling's and our own gear scores and builds how to derive our own score for any build. Sources: ~/d2d-lab/priorart/Kolbot-SoloPlay (also ~/d2d-lab/priorart/SoloPlay-bh, Core/DynamicTiers.js) (DynamicTiers.js, ItemOverrides.js, BuildFiles/*) and internal/gearscore, data/gearTiers, internal/plandata build files. Output is a design doc under docs/research/, no code. Model: Fable (owner asked for it by name on 2026-12-22, so the 'Fable only when the owner asks' rule is satisfied), launched singly by the coordinator, only after gswtsl, slbuilds (slbuildsdata and slbuildsrows) and gsrows are on main. It must NOT start before the align cards merge. Lane: docs/research/ is class commons in lanes.tsv; no code lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A design doc under docs/research/ compares SoloLeveling's and our gear scores and builds per class and proposes how to derive a score for any build, with sources cited and U/V tags
- [ ] #2 No code or data changes
<!-- AC:END -->
