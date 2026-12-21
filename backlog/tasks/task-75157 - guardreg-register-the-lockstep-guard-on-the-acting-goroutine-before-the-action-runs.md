---
id: TASK-75157
title: 'guardreg: register the lockstep guard on the acting goroutine before the action runs'
status: Done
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
verified: offline
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
exclusive: []
contracts: []
result: "merged (87170942fc): guard registers synchronously on the acting goroutine. Box 3 met: the stretched one-core T6 pairs of stretch 3 (TASK-75169) and stretch 5 (TASK-75177) no longer diverge at the extra debug itemat; E vs F identical to the end. Closed by backlog cleanup 2026-12-20. Headless d2d, not the live game."
evidence: "merge 87170942fc (on main before stretch 3 and stretch 5 trees); docs/probes/sr-p5-t6-stretch3.md and sr-p5-t6-stretch5.md (one-core runs identical with the plain run through all game boundaries)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the journalfix worker (itematpin, TASK-75143) by reading the code (U): internal/bot/loop.go:426 starts the guard with go r.guard(...), racing f(tctx). The guard calls Pacer.Watch, which sets its baseline last to p.cur at registration; pinned to one core the registration lands at a different tick, so the guard's poll (pollWith, guardSnapshot, full state read) fires at different steps: plain run fires after step 18 and reads state, pinned run goes straight to the portal verb's debug itemat. Overlaps drvspike (TASK-75154): this is the likely first off-loop actor. Check hot-file ownership before starting (internal/bot/goal.go is a hot file, loop.go is not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 guard() is split into a registration step (Pacer.Watch called synchronously, returning stop) and the wait; registration happens on the acting goroutine before f(tctx) runs
- [x] #2 test: a fake Pacer where the registration is delayed by one chunk still fires the guard at the same virtual ticks
- [x] #3 stretched one-core T6 pair (as sctail ran it) no longer diverges at record 169580 (the extra debug itemat), or the card says not verified
<!-- AC:END -->
