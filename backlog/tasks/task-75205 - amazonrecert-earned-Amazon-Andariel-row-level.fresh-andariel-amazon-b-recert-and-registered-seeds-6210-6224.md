---
id: TASK-75205
title: 'amazonrecert: earned Amazon Andariel row level.fresh-andariel-amazon-b-recert and registered seeds 6210-6224'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T23:12:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75202
  - TASK-75203
  - TASK-75204
  - TASK-75200
  - TASK-75180
priority: medium
ordinal: 69118000
card: "amazonrecert"
branch: agent/board-1220h
lane: next
ship: on
evidence: python3 -I data/seeds/check.py; tools/provingground/andyrecert.py report for the Amazon row
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/amazonrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-amazon-2026-12-20.md card 5 and section 4. Row copies level.fresh-andariel-sorc-b-recert with matrix.classes Amazon and trigger.build sololeveling_amazon_start, knobs as the recert rows (quests.andarielGateLevel 0, quests.board 1, resource.pointsDecisions 1, resource.gearDecisions 1, boss.retreat 1, leveler.gearScore 1), driver board-taps, asserts no_writes and boss_killed Andariel. Seeds 6210 to 6219 plus spares 6220 to 6224 (unused, verified by grep data/seeds and backlog; the doc's 6300 range is taken by act2quests), registered_before_any_run true in the SAME branch before any run. Pass bar: 8 of 10 earned kills. Not verified until the run. Provenance row in docs/probes/test-characters.md only if a setup-written hero is used.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed file registered with registered_before_any_run true; data/seeds/check.py green
- [ ] #2 Row loads (tools/provingground check) and names trigger.build sololeveling_amazon_start
- [ ] #3 LIVE (U): ten earned runs, 'writes after start: 0', pass bar 8 of 10; hidden instance, night window, one run at a time
<!-- AC:END -->
