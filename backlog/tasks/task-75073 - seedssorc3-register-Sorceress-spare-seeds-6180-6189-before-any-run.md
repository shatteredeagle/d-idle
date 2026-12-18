---
id: TASK-75073
title: 'seedssorc3: register Sorceress spare seeds 6180-6189 before any run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:18:00Z'
labels:
  - bot
  - chore
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69022000
card: "seedssorc3"
branch: agent/seedssorc3
lane: now
verified: U
owns:
  - "data/seeds/heldout.d/andyrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Same job as seedssorc2 (TASK-75018): add Sorceress seeds 6180-6189 to andyrecert_g1.spare_seeds.sorc-b-recert AND to andyrecert_g1_spares.seeds.sorc-b-recert (the two lists stay identical), note 'registered 2026-12-18 before any run on them'. JSON stays valid; nothing else changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 6180-6189 in both lists, JSON valid, tools/seeds or hygiene check green
<!-- AC:END -->
