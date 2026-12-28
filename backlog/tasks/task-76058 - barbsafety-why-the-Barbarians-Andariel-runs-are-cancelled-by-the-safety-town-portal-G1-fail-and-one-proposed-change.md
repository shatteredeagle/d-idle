---
id: TASK-76058
title: 'barbsafety: why the Barbarian''s Andariel runs are cancelled by the safety town-portal (G1 fail) and one proposed change'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T05:24:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69467000
card: "barbsafety"
serves: "bot-pilot"
branch: agent/barbsafety
lane: next
verified: U
partial: true
partial_reason: "card only: investigation in progress"
result: "card only, nothing built; not verified live"
evidence: "coordinator relay 2026-12-28, lane-lab stop-loss 00:02"
owns:
  - "docs/research/barb-andariel-safety-portal-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-28: G1 Barbarian FAIL at pin d07a200e9c (1 GREEN, 3 RED at the 4000 vmin cap), competence floor, KEEP READY. Same line as boss.retreat and retreatPct (one change per night).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 evidence from the arm logs under ~/.cache/andyrecert/exp-g1-bar-*: boss runs, cancels by the safety town-portal with life at cancel, deaths, potions at the gate, per arm (129359 to 129362)
- [ ] #2 ONE proposed change as a Barbarian build or profile value in data (not a Go literal) with the answer to: is the threshold class-specific, is potion supply short at the gate, does the arm lose more by cancelling than by fighting; handed to lane-lab as an earned arm test; no play code changed without the lab verdict
<!-- AC:END -->
