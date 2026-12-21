---
id: TASK-75214
title: 'druidrecert: earned Druid Andariel row level.fresh-andariel-druid-b-recert and registered seeds 6255-6269'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T23:15:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75212
  - TASK-75213
  - TASK-75200
  - TASK-75180
priority: medium
ordinal: 69127000
card: "druidrecert"
branch: agent/board-1220h
lane: next
ship: on
evidence: python3 -I data/seeds/check.py; andyrecert report Druid
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/druidrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-druid-2026-12-20.md card 3 (V: no row, no seeds). Clone of the Sorceress recert row, matrix.classes Druid, build sololeveling_druid_start, key druid-b-recert in the seeds file. Seeds 6255 to 6264 plus spares 6265 to 6269 (unused, grep verified), registered before any run. Expectation set honestly: the first run is a measurement; the shared Andariel failures (retreat, potions, dead merc) are not fixed yet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed file registered, check.py green
- [ ] #2 Row loads, names the Start table, asserts no_writes and boss_killed Andariel
- [ ] #3 LIVE (U): earned batch, 'writes after start: 0'
<!-- AC:END -->
