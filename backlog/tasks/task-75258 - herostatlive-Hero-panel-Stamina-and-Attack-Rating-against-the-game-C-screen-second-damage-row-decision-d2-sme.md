---
id: TASK-75258
title: 'herostatlive: Hero panel Stamina and Attack Rating against the game C screen, second damage row decision (d2-sme)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-21T02:23:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: low
ordinal: 69136000
card: "herostatlive"
no_milestone: "closes the live checks of TASK-74780 and TASK-74796"
branch: agent/board-1220n
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "docs/probes/herostat-live-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Runs after the Sorceress experiment (arm slot cap 4). Done when: the probe doc holds both comparisons and the decision.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin and Sorceress with different dex on a hidden lab instance: Hero panel Stamina and Attack Rating equal the game C screen (own window only)
- [ ] #2 second damage row decision recorded with d2-sme
<!-- AC:END -->
