---
id: TASK-76183
title: 'ammoexitreview: review the town.ammoMeleeExit meleeExit path, trace the Amazon stash gold drain, decide ammoFirst, prepare the default flip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T08:37:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69528000
card: "ammoexitreview"
serves: "bot-pilot"
no_milestone: "from G1 Amazon 129502 VOID triage"
branch: agent/ammoexitreview
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab G1 Amazon treatment arms with town.ammoMeleeExit=1 meet the enable_criteria (4 treatment + 2 forced-broke seeds, earned, no stall over 60 vmin, kills/h above 300 on 3 of 4)"
started: 2026-12-30
owns:
  - "internal/town/ammo.go"
  - "internal/town/supplypolicy.json"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.ammoMeleeExit.json"
  - "data/darklaunch/town.ammoFirst.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Amazon 129502 (pin 74d6d90213, VOID) stalled ~3750 vmin broke with an empty quiver (log L100997 'launcher without quiver'; findings ~/.cache/tick lane-bot notes, worker file g1-amazon-129502.md); the fix town.ammoMeleeExit is a dark-launch row defaulting to 0 (internal/env/tuning_town.go:163). lane-lab now runs G1 Amazon with ammoMeleeExit=1 as a treatment arm. Hero-lane card filed by lane-bot at the coordinator's word 2026-12-30; 129502 stays VOID.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Review of internal/town/ammo.go and supplypolicy.json meleeExit against the enable_criteria in data/darklaunch/town.ammoMeleeExit.json, findings written in the card
- [ ] #2 Stash gold 5111 -> 536 between vmin 91 and 228 in G1 Amazon 129502 traced (potions/TPs?) with log lines, and a recommendation whether town.ammoFirst should be on too
- [ ] #3 Default-flip change prepared (data/darklaunch row, knob default 1, test with the Amazon and one other class), NOT merged until the lab treatment arms meet the enable criteria
- [ ] #4 Live check: lab G1 Amazon treatment arms with town.ammoMeleeExit=1 meet the enable_criteria (4 treatment + 2 forced-broke seeds, earned, no stall over 60 vmin, kills/h above 300 on 3 of 4) (live check)
<!-- AC:END -->
