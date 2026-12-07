---
id: TASK-8417
title: 'gameclock: boss slices and bounded fights on game time in the lockstep lab'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-07T17:20:00Z'
updated_date: '2026-12-07T17:20:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 841700
card: "gameclock"
no_milestone: "lab fidelity fix from the earned Sorceress diagnosis"
branch: agent/gameclock
lane: next
verified: U
ship: on
evidence: "lab bot log of a staged boss fight: the game time between two boss runner retreat checks is about the row's sliceMs (1 s), not about 10 s as in docs/probes/sorc-standoff-2026-12-07.md; TestSliceCadenceIsGameTime"
owns:
  - "internal/gclock/clocktimeout.go"
  - "internal/gclock/clocktimeout_test.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "internal/d2denv/env.go"
  - "internal/boss/gametime_test.go"
  - "internal/combat/nest.go"
  - "internal/bot/loop.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/objects.go"
  - "cmd/bossrun/adapter.go"
  - "docs/probes/wallclock-vs-gameclock-2026-12-07.md"
result: ""
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the boss runner reads its retreat line between Attack slices, and the slice was a wall deadline (gclock, scale 1 in the d2d lab) while the lockstep lab steps about ten game seconds per wall second, so the check came every ~10 game seconds instead of 1 (docs/probes/sorc-standoff-2026-12-07.md). Done when: every decision cadence that must be game time follows the run's clock (lab: virtual time; product: unchanged at 1x), with an audit table and a 1x/10x test on two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 gclock.ClockTimeout: game-time deadline on a stepped clock (Pacer.AfterGame, LateClock.AfterGame), wall-scaled fallback otherwise; unit tests
- [ ] #2 Boss attack, clear and explore slices (cmd/d2bot, cmd/bossrun), bounded retreat step, paused fight and object search on ClockTimeout
- [ ] #3 Test: boss runner check cadence equal in game time at 1x and 10x, Paladin and Sorceress rows; product path identical at 1x
- [ ] #4 Audit table and pace of earlier measurements in docs/probes/wallclock-vs-gameclock-2026-12-07.md
<!-- AC:END -->
