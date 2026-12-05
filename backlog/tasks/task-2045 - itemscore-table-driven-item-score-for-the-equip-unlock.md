---
id: TASK-2045
title: 'itemscore: table driven item score for the equip unlock'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 802045
card: "itemscore"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/itemscore
lane: next
verified: U
owns:
  - "internal/itemscore/score.go"
  - "internal/itemscore/weights.json"
  - "internal/itemscore/score_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the equip unlock needs a scorer. Three recipes exist (prior art doc 3.5): Koolo weights with resists counted only to the 75 cap after the difficulty penalty and belt slots first, jcageman distance from the cap and weapon damage per second, Kolbot decade tiers. Done when: a pure function scores an item for a slot, with weights as data per class and build, a merc weight set, and tests with two builds. Weights are D2R starting points tagged U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pure scorer and weights file, tags V/S/U
- [ ] #2 Tests: resists past cap add nothing; a 16 slot belt beats a 12 slot belt
- [ ] #3 Two builds give the order the data says
<!-- AC:END -->
