---
id: TASK-2025
title: 'evademask: a protected section for retreat walks: upkeep, gold interlude, pickup and yield off'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 2025000
card: "evademask"
branch: agent/evademask
verified: offline
result: "Done (offline): merged, the evasive mask is always on (no knob; wiring 0b3dd4a702) and its pure tests pass for Paladin and Sorceress; the change rides in the EARNED Paladin runs of pin 6c033f5d1 (0b3dd4a702 is an ancestor, docs/probes/earned-andariel-f6140-2026-12-18.md) but no targeted live check of portal or refill inside an evasive walk was read. Closed by bclean-todo1 2026-12-20; TASK-1891 dep removed (Done)."
evidence: "internal/combat/evademask_test.go TestEvasiveStepsRunMasked (walks 1, masked 1, portals 0, refills 0) and TestEvasiveMarkIsOffByDefault; wiring commit 0b3dd4a70 on main"
owns:
  - "internal/combat/evademask.go"
  - "internal/combat/evademask_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay switches off precast, pickup and the town worker around every evasive move and passes allowClearing false (Core/SoloEvents.js:522-580); our retreat walk can be interrupted by any of them. Done when: a mover that calls every hook sees zero interrupts for two classes. Depends on card 1891 (nestfight) of the Neo incident.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test: mover whose GoTo calls every hook, count interrupts, Paladin and Sorceress
- [x] #2 no change to the safety decision order
<!-- AC:END -->
