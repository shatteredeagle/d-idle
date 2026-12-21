---
id: TASK-75250
title: 'cfg3waychk: CI check that an arm carries no undeclared knob'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies:
  - TASK-75249
priority: medium
ordinal: 69141000
card: "cfg3waychk"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "tools/ci/knobs3way_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 13, second half (the check under tools/ci). Owner decision 2026-12-20: the four arm-baseline knobs are dropped from new arms (A3). result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Fails when an arm carries a knob outside the scenario row and a declared list; passes on main once the declared list is written
<!-- AC:END -->
