---
id: TASK-75016
title: 'restockloop: failsafe for the endless npc visit failed loop in Restocking after death'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T03:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 68995000
card: "restockloop"
branch: agent/restockloop
lane: next
verified: U
owns:
  - "internal/bot"
  - "internal/town"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
GS 6130 stalled from 21:16:55 EST in step Restocking after death, state dead-recovering, area 1, gold 0; npc visit failed stage trade err context canceled class 148 logged 212101 times.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the 212k npc visit failed loop (GS 6130, npc class 148, gold 0) found and written in the result
- [x] #2 Failsafe: after N failed npc visits in a step the step is given up, logged once; two-class test
- [x] #3 Checked whether Paladin or other Sorceress runs can hit the same loop; result says merged, not verified live
<!-- AC:END -->
