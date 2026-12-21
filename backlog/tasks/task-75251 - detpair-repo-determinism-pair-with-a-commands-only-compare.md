---
id: TASK-75251
title: 'detpair: repo determinism pair with a commands-only compare'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69142000
card: "detpair"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "tools/d2ddet/pair.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 14, Sonnet, size S. No dependency; census cards need it. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The repo script has the private copy's switches; compare is commands-only (read verbs ignored) and says so in its output
- [ ] #2 Six runs on seed 23 identical to the last tick, or the known freeze race is listed (the stretch-5 record repeated on main)
<!-- AC:END -->
