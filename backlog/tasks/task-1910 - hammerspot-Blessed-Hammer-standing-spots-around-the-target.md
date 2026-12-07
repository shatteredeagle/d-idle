---
id: TASK-1910
title: >-
  hammerspot: Blessed Hammer standing spots around the target (SoloLeveling
  idea)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 769000
card: "hammerspot"
no_milestone: "follows sololeveling research"
branch: agent/kolbotlane2
lane: later
verified: offline
result: "Difference read: our hammer aim casts at the target from wherever the hero stands (stance.go H1 unresolved), SoloLeveling stands at fixed offsets with a collision check. Pure chooser hammerSpot with polar offsets as profile data (hammerSpots on the four Paladin hammer profiles) lands with tests; not wired into the fight loop (U live, H1)."
owns:
  - "internal/combat/hammerspot.go"
  - "internal/combat/hammerspot_test.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
evidence: "merged to origin/main in 5d0543fb8 (agent/kolbotlane2); internal/combat/hammerspot_test.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling stands at fixed offsets from the target for hammers, with a collision check and a different set for a walking monster (ClassAttackOverrides.js lines 969-1017). Our Paladin buys Blessed Hammer at clvl 18. First step: compare with our aim code (U), close as done if equal. Done when: a pure spot chooser with offsets as data passes tests. Offsets are ours, derived from our own geometry, not copied.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 first: read our hammer aim and write the difference in the result
- [x] #2 chosen spot is one of the offsets and unblocked; fallback when none is free
<!-- AC:END -->
