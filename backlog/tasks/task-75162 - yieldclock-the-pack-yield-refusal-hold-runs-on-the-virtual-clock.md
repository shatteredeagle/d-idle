---
id: TASK-75162
title: 'yieldclock: the pack-yield refusal hold runs on the virtual clock'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T21:57:00Z'
updated_date: '2026-12-20T03:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69084000
card: "yieldclock"
branch: agent/yieldclock
lane: next
verified: U
owns:
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/bot/yield_test.go"
  - "internal/bot/yield.go"
exclusive: []
result: "Verified headless, not in the live game. PackYield now holds on the env clock (cmd/d2bot/behaviors.go, internal/d2dcombat/rig.go); fake-clock test TestPackYieldRefusalHoldFakeClock. Delayed T6 pair (DELAY_RUN=B DELAY_MS=8, seed 23, 60000 ticks, autoloot on) identical for 381,974 records / 243 checkpoints through all four games (past record 326173 / tick 16043), then only the known run-end race (step 3 vs save), after masking the WaitInGame:283 boundary poll (separate open finding)."
evidence: "go test -p 1 ./internal/bot -run PackYield; pair.sh yc in det-yc on the worker host with a scratch build of this branch merged with agent/journalfix and agent/keytick; d2ddet compare on journals with grep -v WaitInGame:283: DIVERGE only at record 381974 (run end)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
t6stretch2 section 2: internal/bot/yield.go:84-89 returns at once while now().Before(heldUntil) with now = wall because YieldDeps.Now is nil; the delayed run therefore takes the hold at a different time than the plain one and the commands diverge (A reads state from the walk, C from PackYield). Changes a game command.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 YieldDeps.Now is set from the env clock (e.Clock.Now) in cmd/d2bot/behaviors.go packYield and internal/d2dcombat/rig.go yield, as Options.Now was for tooltips; wall mode unchanged; fake-clock test: hold 2 s, two calls inside and one after
- [x] #2 the delayed T6 pair (DELAY_RUN=B DELAY_MS=8) compares identical through game 4 (record 326173, tick 16043 in the stretch2 run)
<!-- AC:END -->
