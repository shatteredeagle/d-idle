---
id: TASK-75211
title: 'barbrecert: earned Barbarian Andariel row level.fresh-andariel-barbarian-b-recert on the SoloLeveling Start table and registered seeds 6240-6254, with the A/B arm against the default'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T23:14:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75208
  - TASK-75200
  - TASK-75180
priority: medium
ordinal: 69124000
card: "barbrecert"
branch: agent/board-1220h
lane: next
ship: on
evidence: python3 -I data/seeds/check.py; andyrecert report for both Barbarian arms
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/barbrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-barbarian-2026-12-20.md cards 1 and 4 (V: no earned Barbarian row or seeds exist; the SoloLeveling arm sololeveling_barbarian_start has never run). Two rows, copy of level.fresh-andariel-b-recert with Barbarian: arm a the SoloLeveling Start table, arm b the default barbarian_melee_normal30; owner rule: align with SoloLeveling unless proven bad in our earned run. Seeds 6240 to 6249 plus spares 6250 to 6254, registered_before_any_run before any run; the 6240 range is unused (grep verified). Expectation U: Andariel is the wall.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed file registered, check.py green
- [ ] #2 Both rows load and name their build explicitly
- [ ] #3 LIVE (U): earned runs per arm, 'writes after start: 0', 8 of 10 pass bar judged by the runner
<!-- AC:END -->
