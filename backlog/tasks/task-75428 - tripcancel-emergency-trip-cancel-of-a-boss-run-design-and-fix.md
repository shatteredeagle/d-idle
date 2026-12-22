---
id: TASK-75428
title: 'tripcancel: emergency trip cancel of a boss run, design and fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T19:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69239000
card: "tripcancel"
no_milestone: "bot lane fix on the necrogate follow-up"
branch: agent/tripcancel
lane: next
verify: live
verified: offline
result: "merged, not verified live: guard holds the emergency trip while the boss staging portal is open and life >= potionEmergencyPct"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a necro Andariel arm shows fewer 'cancelled from outside ... town trip due' lines per attempt"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/bot/journal.go"
  - "internal/bot/stagehold.go"
  - "internal/bot/stagehold_test.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
exclusive: []
contracts: []
evidence: go test -p 1 -short ./internal/bot ./cmd/d2bot (worker host) ok; TestStagePortalHoldsEmergencyTrip Sorceress+Necromancer; GOOS=windows vet ok
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: necrogate 2026-12-22 blocker 4: `boss run cancelled from outside ... cause bot: town trip due` (task.go, errTripDue raised in loop.go guard). The "emergency" trip is the no-healing-potion trip (choresDue: Belt.HP == 0), not a life-critical one. With the staging portal open the boss script's own retreat (row retreatPct 50 for the necromancer, above combat.potionEmergencyPct 30) already walks to the portal, heals, buys potions and returns; the guard cancel instead drops the portal and the run, and the restart builds a fresh runner (trips back to 0, `trip 1/4` again). The trip cap (row maxTrips) only caps portal round trips inside one run.
Fix (code only, no knob, no data): the guard holds an emergency trip while a boss run has its staging portal open and life is at or above combat.potionEmergencyPct (cmd/d2bot OpenPortal -> Runner.NoteStagePortal; cleared by setBossRun(false)); below it the cancel stays the last resort. errTripDue stays unexported: internal/boss has no consumer. Done when: offline test on Sorceress and Necromancer passes; live check open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: a necro Andariel arm shows fewer 'cancelled from outside ... town trip due' lines per attempt (live check)
<!-- AC:END -->
