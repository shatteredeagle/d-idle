---
id: TASK-8417
title: 'gameclock: boss slices and bounded fights on game time in the lockstep lab'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T17:20:00Z'
updated_date: '2026-12-07T17:20:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 841700
card: "gameclock"
no_milestone: "lab fidelity fix from the earned Sorceress diagnosis"
branch: agent/gameclock
lane: next
live_check: "In an Earned run that reaches the Andariel boss runner (Paladin or Sorceress row of andyrecert), grep the bot log for the boss runner's retreat-check lines ('combat staged' / 'boss view') and compare the game-time gap between two checks from the journal vtMs field; success: gap about the row sliceMs (1 s game time), not about 10 s as in docs/probes/sorc-standoff-2026-12-07.md. Runs 6140 and 3007 have the lines but their per-check game-time gap was not computed."
verified: U
ship: on
evidence: "lab bot log of a staged boss fight: the game time between two boss runner retreat checks is about the row's sliceMs (1 s), not about 10 s as in docs/probes/sorc-standoff-2026-12-07.md; TestSliceCadenceIsGameTime | 2026-12-24 verifybatch1, tip 8c98abb7e5: S2 and P2 have 'boss view' (Blood Raven shown) and 'combat staged' lines but the boss-view lines carry no vtMs and no Andariel boss-runner gap was computed from the journal; not shown, stays Verify"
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
result: "gclock.ClockTimeout ends a context after d of the run clock (Pacer.AfterGame on the stepping goroutine under lockstep, 8x wall backstop; the old wall-scaled deadline elsewhere, so the product at 1x is unchanged). Boss attack/clear/explore slices (d2bot, bossrun), the bounded retreat step, the paused fight and the object search use it. Class-agnostic, no build data. Tests: TestSliceCadenceIsGameTime (Paladin and Sorceress rows, 1x and 10x identical, 1 s game slices), gclock and Pacer units. NOT verified live or in the arena: A/B owed (coordinator). Audit and pace of earlier runs: docs/probes/wallclock-vs-gameclock-2026-12-07.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the boss runner reads its retreat line between Attack slices, and the slice was a wall deadline (gclock, scale 1 in the d2d lab) while the lockstep lab steps about ten game seconds per wall second, so the check came every ~10 game seconds instead of 1 (docs/probes/sorc-standoff-2026-12-07.md). Done when: every decision cadence that must be game time follows the run's clock (lab: virtual time; product: unchanged at 1x), with an audit table and a 1x/10x test on two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gclock.ClockTimeout: game-time deadline on a stepped clock (Pacer.AfterGame, LateClock.AfterGame), wall-scaled fallback otherwise; unit tests
- [x] #2 Boss attack, clear and explore slices (cmd/d2bot, cmd/bossrun), bounded retreat step, paused fight and object search on ClockTimeout
- [x] #3 Test: boss runner check cadence equal in game time at 1x and 10x, Paladin and Sorceress rows; product path identical at 1x
- [x] #4 Audit table and pace of earlier measurements in docs/probes/wallclock-vs-gameclock-2026-12-07.md
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): S2 and P2 have 'boss view' (Blood Raven shown) and 'combat staged' lines but the boss-view lines carry no vtMs and no Andariel boss-runner gap was computed from the journal; not shown, stays Verify
