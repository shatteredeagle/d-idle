---
id: TASK-75157
title: 'guardreg: register the lockstep guard on the acting goroutine before the action runs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T20:21:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69079000
card: "guardreg"
branch: agent/guardreg
lane: next
verified: U
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC3 is a lab replay (stretched one-core T6 pair), not run here"
result: "merged, not verified live: guard registers synchronously on the acting goroutine; AC3 (stretched one-core T6 replay) is a lab run"
evidence: "go test -p 1 -run Guard ./internal/bot; TestGuardRegistersBeforeTheActionRuns"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the journalfix worker (itematpin, TASK-75143) by reading the code (U): internal/bot/loop.go:426 starts the guard with go r.guard(...), racing f(tctx). The guard calls Pacer.Watch, which sets its baseline last to p.cur at registration; pinned to one core the registration lands at a different tick, so the guard's poll (pollWith, guardSnapshot, full state read) fires at different steps: plain run fires after step 18 and reads state, pinned run goes straight to the portal verb's debug itemat. Overlaps drvspike (TASK-75154): this is the likely first off-loop actor. Check hot-file ownership before starting (internal/bot/goal.go is a hot file, loop.go is not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 guard() is split into a registration step (Pacer.Watch called synchronously, returning stop) and the wait; registration happens on the acting goroutine before f(tctx) runs
- [x] #2 test: a fake Pacer where the registration is delayed by one chunk still fires the guard at the same virtual ticks
- [ ] #3 stretched one-core T6 pair (as sctail ran it) no longer diverges at record 169580 (the extra debug itemat), or the card says not verified
<!-- AC:END -->
