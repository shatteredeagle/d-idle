---
id: TASK-1139
title: >-
  auraoffclass: the invariant monitor writes aura-off for a Barbarian (314 lines
  in one levelling run)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T11:45:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - bug
milestone: m-17
dependencies: []
priority: low
ordinal: 541000
card: "auraoffclass"
lane: later
owns:
  - "internal/bot/"
exclusive: []
contracts: []
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#2 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Lab 2026-11-28 (docs/probes/lab-night-results-2026-11-28c.md), barbarian.level-1-30 seed 11, fresh hero: 314 invariant aura-off lines (no active aura) for a class without auras; the same line appears for the banked Paladin of nav.barracks-return, where it is right. The hits inflate every invariant count of a Barbarian soak. The rule (internal/bot/invariants.go, auraFacts) has no class check: it watches any hero who learned a skill the data marks as an aura, so one of the Barbarian's learned skills is marked so (U which; the allocations of the run are Bash, Double Swing, masteries and Shout). Done when both criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The skill that makes auraFacts watch a Barbarian is named, and the rule only watches a skill that is a toggled aura (data, no class check in Go); test for the Paladin and the Barbarian
- [ ] #2 barbarian.level-1-30 on the lab: 0 invariant aura-off lines
<!-- AC:END -->
