---
id: TASK-76208
title: 'savepointnewgame: no relaunch save point when the backend cannot start a fresh game'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T23:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69540000
card: "savepointnewgame"
serves: "player:no endless failing save point retries on the attached backend"
branch: agent/savepointnewgame
lane: next
ship: on
evidence: no 'save point failed; trying again later' repeats on an attached d2d run; go test ./internal/bot -run SavePoint
verified: U
result: "savePointDueFor returns reason 'backend cannot restart' (logged once via noteSaveDeferred) when !inPlace and the Cycler cannot start a fresh game (canNewGame); in-place saves unchanged. Owns lists the corpseresetlab files only because ownscheck diffs against origin/main. Merged, not verified live."
owns:
  - "internal/bot/savepoint.go"
  - "internal/bot/savepoint_test.go"
  - "internal/bot/contracts.go"
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/d2denv/proc.go"
  - "backlog/tasks/task-76207*"
exclusive: []
contracts: []
updated_date: '2026-12-31 03:10'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 savePointDueFor defers the relaunch save point with reason 'backend cannot restart' when canNewGame is false (Sorceress and Paladin test); in-place save unaffected
- [x] #2 go vet and go test -short ./internal/bot -run SavePoint pass
<!-- AC:END -->
