---
id: TASK-76173
title: 'gatedoorctx: Fight cut by a nav-leg context deadline during the Andariel gate door walk: find which ctx Kill receives, propose the fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T02:17:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69524000
card: "gatedoorctx"
serves: "bot-pilot"
no_milestone: "design/investigation from earned E2 evidence"
branch: agent/bosscards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a until a fix exists: a proposal card, the fix gets its own card and earned run"
started: 2026-12-29
owns:
  - "internal/bot/gatedoorctx_proposal.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-hero traced the 23 end=error fights in E2 run 3610 (all before the Andariel kill at 20:32:48.8): a fight is cut by a context deadline from the gate door walk (nav.GoTo < Fighter.move < engage < fight < Kill, door 80,135); Kill re-enters with a dead ctx and burns about 22 zero-kill fights in 2 s. Likely origin (U): the bot step timeout gclock.WithTimeoutCause(actx, timeout, errStepTimeout) at internal/bot/loop.go:427; nothing says a nav-leg deadline should cancel a fight (gatedoor.go:112 says the opposite). Do NOT start the fix before the proposal; a play change needs an earned run. Hero telemetry change fightenderr2 (end=aborted) is queued separately.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Add context.Cause to the move error log, find which ctx Kill receives during the gate door walk, with log lines
- [ ] #2 Proposal names the fix (file and function) and the earned run that would prove it; coordinator accepts before code
- [ ] #3 Live check: n/a until a fix exists: a proposal card, the fix gets its own card and earned run (live check)
<!-- AC:END -->
