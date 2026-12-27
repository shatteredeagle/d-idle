---
id: TASK-75937
title: 'voiddoor: door-bench VOID, bot loops on a shut door with no town portal and never reaches Andariel'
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
ordinal: 69420000
card: "voiddoor"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26g
lane: next
verified: U
owns:
  - "internal/bot/goal.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by lane-lab 2026-12-26 (owner unclear: internal/bot/goal.go is the hot file, areaskip.go/loop.go may also be involved; coordinator settles). Repro: doorbench KB baseline seed 7501, chicken-high 7501, no-kit-nogold 7500 (outside the repo, worker host ~/.cache/doorbench-KB). Bot log: WARN 'travel: the way out is a shut door of the neighbour, leaving by town portal' (Barracks to Outer Cloister), then 'travel: town portal failed: town: no town portal available (walk to town failed: nav: no exit to that level)' 8 times, then Save and Exit; the bot never fights Andariel. Result: VOID 'no boss decision for Andariel in 35 game minutes'. Done when the VOID rate of the door bench baseline cell drops, measured by lane-lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 door-bench Sorceress key 2730 baseline: VOID 'no boss decision' rate falls from 30% (KB 9/30)
<!-- AC:END -->
