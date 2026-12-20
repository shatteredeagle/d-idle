---
id: TASK-75161
title: 'waitpoll: out-of-game state polls at game boundaries are journal-neutral'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T21:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69083000
card: "waitpoll"
branch: agent/waitpoll
lane: next
verified: U
result: "code and unit tests done (Unjournaled ctx, WaitInGame polls skip the journal); NOT verified live: pair run not done (host load 17), box 2 open"
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
  - "internal/d2denv/proc.go"
  - "internal/d2denv/proc_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
t6stretch2 (docs/probes/sr-p5-t6-stretch2.md section 1): the delayed run diverges at record 81375 only because the number of wall-timed state polls differs; journal-level, no effect on game state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Proc.WaitInGame (proc.go:283) polls state on a wall 500 ms timer: those out-of-game polls are not journaled, or carry a marker the comparer skips (out of game nothing steps, so the count cannot be tick-based; the journal already masks the socket path the same way); test
- [ ] #2 a pair run (PAR=2 AUTOLOOT=on DELAY_RUN=B DELAY_MS=8 ./pair.sh x d2bot 23 60000 40m 2) compares identical through the first game boundary without a filter
<!-- AC:END -->
