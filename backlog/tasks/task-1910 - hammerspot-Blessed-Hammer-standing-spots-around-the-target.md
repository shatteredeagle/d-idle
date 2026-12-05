---
id: TASK-1910
title: 'hammerspot: Blessed Hammer standing spots around the target (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 769000
card: "hammerspot"
no_milestone: "follows sololeveling research"
branch: agent/hammerspot
lane: later
verified: U
result: ""
owns:
  - "internal/combat/hammerspot.go"
  - "internal/combat/hammerspot_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling stands at fixed offsets from the target for hammers, with a collision check and a different set for a walking monster (ClassAttackOverrides.js lines 969-1017). Our Paladin buys Blessed Hammer at clvl 18. First step: compare with our aim code (U), close as done if equal. Done when: a pure spot chooser with offsets as data passes tests. Offsets are ours, derived from our own geometry, not copied.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 first: read our hammer aim and write the difference in the result
- [ ] #2 chosen spot is one of the offsets and unblocked; fallback when none is free
<!-- AC:END -->
