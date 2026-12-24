---
id: TASK-75155
title: 'ticksync1: move the off-loop game actors onto the decision loop as requests'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T20:20:00Z'
updated_date: '2026-12-24T13:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
milestone: m-14
dependencies: []
priority: medium
ordinal: 69077000
card: "ticksync1"
branch: agent/ticksync1
lane: later
verified: U
lane_note: "re-scoped by backlog cleanup 2026-12-20: drvspike (TASK-75154, docs/probes/drvspike.md section 5) found only save and quit off the owner in T6 runs, guardreg and featsread are merged and the stretched T6 is green to the run end (sr-p5-t6-stretch5.md); what is left is questboard, invdesk, feats and pact on the loop (25 to 40 h, U), not exercised by any T6; start when a T6 that exercises them (quest turn-in) shows a divergence"
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dinput/pacer.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
drvproto section 5; size 25 to 40 h (U) until drvspike sizes it. Proposed: do not start before drvspike reports.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the off-loop game actors found by drvspike (quest hand-in, auto hand-in, item choice, invdesk capability read and others) are decision-loop requests; the owner check becomes a refusal under lockstep
- [ ] #2 drvspike's table is empty on both pairs; stretched T6 with D2DCTL_DELAY_MS=8 identical to a plain run
- [ ] #3 tests on two builds where a policy is touched; owns widened to the files the table names
<!-- AC:END -->
