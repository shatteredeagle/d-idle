---
id: TASK-75767
title: 'supplyarm: earned arms of Barbarian, Amazon, Necromancer with town.classSupply on vs off'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-24T21:38:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies:
  - TASK-75766
priority: medium
ordinal: 69371000
card: "supplyarm"
no_milestone: "follows card supplyknob (class-survival study item 4)"
branch: agent/supplyarm
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "6 earned arms (3 classes x knob on/off) x 3 seeds each, writes after start: 0; deaths per run and potions drunk per arm in the probe doc"
started: 2026-12-24
controls: TODO
owns:
  - "docs/probes/class-supply-arms-2026-12-24.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 arms registered: Barbarian, Amazon, Necromancer, knob off vs on (town.classSupply 0/1), 3 seeds each, seeds registered before any run
- [ ] #2 every arm earned: writes after start: 0; signals deaths per run and healing potions drunk
- [ ] #3 result table and verdict in docs/probes/class-supply-arms-2026-12-24.md (needs the bot card that wires town.SupplyPolicy into the kit gates; without it only the town trip reasons change)
- [ ] #4 Live check: 6 earned arms (3 classes x knob on/off) x 3 seeds each, writes after start: 0; deaths per run and potions drunk per arm in the probe doc (live check)
<!-- AC:END -->
