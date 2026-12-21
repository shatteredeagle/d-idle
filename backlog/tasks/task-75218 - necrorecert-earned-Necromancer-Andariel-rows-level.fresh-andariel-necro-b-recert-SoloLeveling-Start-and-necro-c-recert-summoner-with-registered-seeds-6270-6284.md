---
id: TASK-75218
title: 'necrorecert: earned Necromancer Andariel rows level.fresh-andariel-necro-b-recert (SoloLeveling Start) and necro-c-recert (summoner) with registered seeds 6270-6284'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T23:16:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75216
  - TASK-75217
  - TASK-75200
  - TASK-75180
priority: medium
ordinal: 69131000
card: "necrorecert"
branch: agent/board-1220h
lane: next
ship: on
evidence: python3 -I data/seeds/check.py; andyrecert report Necromancer
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/necrorecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 5 and card 6 (V: no earned Necromancer run exists; necro-b and necro-c rows are the registered arms in TASK-21500). Copy the -b-recert form; ROWS entry via andyrecertclass. Seeds 6270 to 6279 plus spares 6280 to 6284 (unused, grep verified), registered before any run, one run per seed, each used once. The earned runs (6 + 6) are the live AC. Open unknowns a run answers: army re-summon under mana pressure, curse state read, merc Rogue timing (all U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed file registered, check.py green
- [ ] #2 Both rows load and name distinct builds
- [ ] #3 LIVE (U): earned runs on the registered seeds, 'writes after start: 0'; evidence for necroslstart and necromerc
<!-- AC:END -->
