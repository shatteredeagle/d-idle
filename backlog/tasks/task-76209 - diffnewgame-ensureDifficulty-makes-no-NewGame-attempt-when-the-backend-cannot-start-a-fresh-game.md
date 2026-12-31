---
id: TASK-76209
title: 'diffnewgame: ensureDifficulty makes no NewGame attempt when the backend cannot start a fresh game'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T00:21:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69540000
card: "diffnewgame"
serves: "player:no failing difficulty restarts on the attached backend"
branch: agent/diffnewgame
lane: next
ship: on
evidence: no ErrUnsupported 'attached d2d cannot be restarted' from ensureDifficulty on an attached run; go test ./internal/bot -run DiffNewGame
verified: U
result: "ensureDifficulty returns before diffTries++ and NewGame when canNewGame(Cycler) is false (log reason backend cannot start a fresh game, retry in 10 min, no diffBan). Merged, not verified live."
owns:
  - "backlog/tasks/task-76207 - corpseresetlab-corpse-reset-first-is-not-chosen-when-the-attached-backend-cannot-restart-the-game.md"
  - "internal/bot/goal.go"
  - "internal/bot/diffnewgame_test.go"
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/bot/contracts.go"
  - "internal/d2denv/proc.go"
exclusive: []
contracts: []
updated_date: '2026-12-31 03:39'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ensureDifficulty makes no NewGame call and no diffBan entry when the Cycler cannot start a fresh game; logs once per interval (Sorceress and Paladin test; a capable backend still starts the game)
- [x] #2 go vet, go test -short ./internal/bot -run 'Difficulty|DiffNewGame' and GOOS=windows vet pass
<!-- AC:END -->
