---
id: TASK-76142
title: 'pgscen: stale board and malus asserts, quest_bits bit, Sorceress malus setup'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T14:02:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69509000
card: "pgscen"
serves: "evidence"
branch: agent/pgfollow
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/scenarios/cain.json"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Scenario-side fixes from lab runs (agent/pgrows c78774f8b3, agent/pgact1 adea308f9b): board.prereq-not-accepted asserts a log phrase the run state machine replaced; board.sm.* triggers use wall seconds (host pace 15-30), retarget to board state; board.hold.restock asserts a hold line the trip layer bypasses; act1.tools.malus wants bit 0x0001 vs seeded 0x000c; tools.malus Sorceress setup 'item equip 30 3' refused. Commons path class, no session: lane-bot picks it up.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Retarget board.prereq-not-accepted and board.sm triggers
- [ ] #2 Fix malus quest_bits want bit and Sorceress setup
<!-- AC:END -->
