---
id: TASK-75239
title: 'beltgridclick: take a potion out of a belt box with the belt grid''s own coordinates, not the paper-doll belt slot'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T00:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: low
ordinal: 69133000
card: "beltgridclick"
branch: agent/beltgridclick
lane: next
ship: on
evidence: "RK6186C 109 of 109 'belt grade: could not move a potion out ... belt box N did not lift'; RN6180 118 belt grade lines, same error"
verified: U
partial: true
partial_reason: "card filed, work not started: AC1 is a lane-lab probe (which click lifts a belt potion); code waits for it"
result: "not started: card only (probe first)"
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltslot_test.go"
  - "internal/town/sim/sim.go"
  - "internal/town/sim/input.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Verify candidate (2): beltslotlift (TASK-5420, merged 2026-12-07) made the failure harmless but the swap never works: the rectangle clicked is the paper-doll belt slot, which lifts the worn belt. Value low-medium (Akara sells only Minor; loot gives Light Healing). AC1 is a lane-lab probe; do not code before it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 LIVE PROBE (lane-lab, hidden instance, U): which click or key lifts a potion out of a belt box (the HUD belt grid, probably opened with the belt hotkey) in d2d; layout coordinates recorded
- [ ] #2 beltToPack (internal/town/beltrepair.go:91-121) uses the belt grid coordinates found by the probe instead of lay.Slots[belt] (the paper-doll slot, which lifts the worn belt); the put-the-belt-back guard stays
- [ ] #3 Sim flag test, Sorceress and Paladin: a belt potion moves to the pack and a better pack potion goes into the box; unknown class errors naming it
- [ ] #4 go vet + go test -p 1 for internal/town and every changed package; windows vet line; tools/preflight-local.sh clean
- [ ] #5 LIVE (lane-lab): on an arm with a better potion in the pack, 'belt grade: swapping' is followed by success and 'could not move a potion out' = 0
<!-- AC:END -->
