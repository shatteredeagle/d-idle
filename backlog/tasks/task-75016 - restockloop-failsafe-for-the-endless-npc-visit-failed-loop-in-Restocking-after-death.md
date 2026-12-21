---
id: TASK-75016
title: >-
  restockloop: failsafe for the endless npc visit failed loop in Restocking
  after death
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T03:52:00Z'
updated_date: '2026-12-18T06:39:00Z'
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
result: "Cause: the self-pause after 8 deaths made the guard cancel every action with errPause while step() re-entered finishRecovery ahead of the pause and auto-resume, so the restock never ended (213k cancelled Akara visits). Fix: auto-resume first, a paused runner parks with the recovery open; restock given up after 5 failed chore actions (logged once); cancelled visits not logged as vendor failures. Any class with a self-pause during recovery can hit it, not only gold 0. Merged, not verified live."
evidence: "go test -p 1 ./internal/bot ./internal/town on the worker host; TestSelfPausedRecoveryParksInsteadOfRestockLoop fails without the loop.go change (Sorceress and Paladin)"
live_check: "earned row that ends in self-pause after 8 deaths: success: bot.log shows no endless 'npc visit failed' loop, the runner parks with the recovery open and resumes"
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
