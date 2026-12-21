---
id: TASK-75193
title: 'act2arrivalrow: scope the arrival-crowd rule off the Act 2 quest chunks (it broke cube and amulet)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69107000
card: "act2arrivalrow"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat (TestArrivalOffOnAct2QuestChunks); live: no 'arrival crowd' retreat line inside the cube and amulet legs"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/arrival.go"
  - "internal/plandata/admission.json"
  - "internal/combat/arrival_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-code-vs-sololeveling-2026-12-20.md section 3, 4 and card 5, docs/probes/act2-cube-amulet-triage-2026-12-13.md (V: the arrival crowd rule is ours and was measured to break the cube and amulet legs; SoloLeveling walks fixed points through the temple). Today the drills switch it off with combat.arrivalRowOff; make the off state data on the Act 2 quest chunk rows so the earned run does not need the knob. Includes the earned arrival leg check (card arrival-earned-act2 of docs/probes/paladin-act2-code-2026-12-20.md): the arrival rule on, cube and amulet legs, zero-write kit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: arrival rule inactive for the Act 2 cube and amulet chunk ids, active on Act 1 rows (unchanged)
- [ ] #2 Two-build test: Paladin and Sorceress, rule off on the chunk, on elsewhere
- [ ] #3 LIVE (U): earned run through cube and amulet without combat.arrivalRowOff set; ledger 'writes after start: 0'
<!-- AC:END -->
