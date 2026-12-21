---
id: TASK-75207
title: 'assassinrecert: earned Assassin Andariel row level.fresh-andariel-assassin-b and registered seeds 6225-6239'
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
  - TASK-75206
  - TASK-75180
priority: medium
ordinal: 69120000
card: "assassinrecert"
branch: agent/board-1220h
lane: next
ship: on
evidence: python3 -I data/seeds/check.py; runner boss_killed Andariel on the Assassin row
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/assassinrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-assassin-2026-12-20.md card 1 and run recipe (V: no row exists). Copy of the level.fresh-andariel-necro-b row, matrix.classes Assassin, trigger.build sololeveling_assassin_start, launcher class 6 (class key assassin), same knobs and taps, budget 4000 virtual and 600 wall minutes, asserts no_writes and boss_killed Andariel. Seeds 6225 to 6234 plus spares 6235 to 6239 (the doc proposed 6700, outside the 6210 up convention; unused verified by grep), registered_before_any_run in the SAME branch before any run. Judge with the runner boss_killed and the ledger label until the shared andyrecertclass lands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed file registered, check.py green
- [ ] #2 Row loads and names the Start table
- [ ] #3 LIVE (U): first earned batch reports 'writes after start: 0'; look at trap census, mana-out count and the weapon at clvl 6, 12, 18; after a kill the owner decides the catalog default flip
<!-- AC:END -->
