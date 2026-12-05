---
id: TASK-1892
title: 'pinfirst: count a failed retreat at once, drink before a second retreat'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 741892
card: "pinfirst"
no_milestone: "neo incident follow-up"
lane: next
branch: agent/nestfight
verified: S
owns:
  - "internal/combat/pinfirst.go"
  - "internal/combat/pinfirst_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/crowd.go"
  - "internal/combat/nest.go"
exclusive: []
contracts: []
result: "Verified offline, not live. A crowd retreat step that leaves the hero within 2 subtiles pins at once (one no-op, was two) when its bounded walk ends and is remembered for combat.crowdFailSec (5): no second retreat in that window, so the ready potion is drunk and else the hero fights; the flee of abortFight is bounded and respects the pin. Knobs: combat.crowdStepSec (3, the step deadline) and combat.crowdFailSec (5, the memory); defaults ship ON (defect fix). Offline tests Paladin and Sorceress in internal/combat/nestguard_test.go."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md: pin was only declared at the unwind, and at 41 percent the ladder preferred a retreat that had just gone nowhere. Done when: offline tests pass; related to TASK-1891 (do that first or together).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A retreat that left the hero within pinRadius counts when the walk ends or its own 3 s deadline passes, not when the 15 s safety context dies
- [x] #2 With a failed retreat in the last 5 s the potion comes before another retreat; two builds tested offline
- [x] #3 Result names which knobs (if any) carry the 3 s and the 5 s
<!-- AC:END -->
