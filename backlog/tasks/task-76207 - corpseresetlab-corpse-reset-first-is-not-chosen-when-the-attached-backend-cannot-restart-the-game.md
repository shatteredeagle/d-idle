---
id: TASK-76207
title: 'corpseresetlab: corpse reset-first is not chosen when the attached backend cannot restart the game'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T23:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 69539000
card: "corpseresetlab"
serves: "player:the hero fetches its body instead of failing a game restart"
branch: agent/corpseresetlab
lane: next
ship: on
evidence: "corpse.stonyfield.death-retrieve live run: 'corpse attempt ... retrieved=true'; no 'attached d2d cannot be restarted'; go test of the changed package"
verified: U
result: "resetFirst returns false (log line 'corpse: reset first skipped, the backend cannot start a fresh game') when the Cycler implements NewGameChecker and says no (d2denv.Cycler.CanNewGame = Managed); the normal field retrieval runs. Merged, not verified live. Second problem (death in Stony Field with nothing on it) not fixed: a consequence of the abandoned body."
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/bot/contracts.go"
  - "internal/d2denv/proc.go"
exclusive: []
contracts: []
updated_date: '2026-12-31 02:12'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 resetFirst is false when the Cycler cannot start a fresh game, with a log line (Sorceress and Paladin test)
- [x] #2 go vet and go test -short ./internal/bot ./internal/d2denv pass
<!-- AC:END -->
