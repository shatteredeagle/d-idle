---
id: TASK-75938
title: 'voidgate: door-bench VOID, bot loops on stalled-area gate skip and farms Blood Moor instead of going to the boss'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T23:45:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69421000
card: "voidgate"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26g
lane: next
verified: U
owns:
  - "internal/bot/areaskip.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by lane-lab 2026-12-26 (owner unclear: internal/bot/areaskip.go, loop.go, goal.go). Repro: doorbench KB baseline seed 7504 (also 7502: leveling target Catacombs L1 unreachable, recovery gold < kit, merc revive skipped for gold). Bot log 7504: 103x WARN 'failsafe: skipped the stalled target area Blood Moor reason=gate' and 45x 'area wait: all areas banned/skipped, farming Blood Moor anyway'; the bot never goes for Andariel, VOID 'no boss decision in 65 game minutes'. Done when the VOID rate of the door bench baseline cell drops, measured by lane-lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 door-bench Sorceress key 2730 baseline: VOID 'no boss decision' rate falls from 30% (KB 9/30)
<!-- AC:END -->
