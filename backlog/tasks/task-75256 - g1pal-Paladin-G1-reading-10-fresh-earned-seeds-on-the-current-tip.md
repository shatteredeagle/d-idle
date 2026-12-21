---
id: TASK-75256
title: 'g1pal: Paladin G1 reading, 10 fresh earned seeds on the current tip'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T02:07:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies:
  - TASK-75255
priority: high
ordinal: 69136000
card: "g1pal"
no_milestone: "gate reading for the G1 rule card g1rule"
branch: agent/board-1220m
lane: next
verified: U
partial: true
partial_reason: "card filed by the coordinator; the run happens later in lane-lab"
result: "OPEN, not run yet (owner approved the G1 rule 2026-12-20; this card is the gate reading). Not verified live."
controls: TODO
owns:
  - "docs/probes/g1-paladin-current-tip-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved 2026-12-20 the G1 rule (current engine, one attempt per code version). Run after the Sorceress experiment (max 4 concurrent arm slots, freeze lifted by the coordinator). Seeds from the reserved range, registered before the start. Done when: the table and verdict are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 10 fresh Paladin seeds run earned (writes after start 0) on one pinned current tip, one attempt each
- [ ] #2 kills per seeds table in the probe doc with config hash and tip; read against 5 of 10 (0.1.9) and 8 of 10
<!-- AC:END -->
