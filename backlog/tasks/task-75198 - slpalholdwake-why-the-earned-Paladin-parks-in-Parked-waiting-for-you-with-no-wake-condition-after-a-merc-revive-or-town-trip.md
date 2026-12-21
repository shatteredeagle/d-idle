---
id: TASK-75198
title: 'slpalholdwake: why the earned Paladin parks in ''Parked: waiting for you'' with no wake condition after a merc revive or town trip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69112000
card: "slpalholdwake"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/bot ./internal/questboard -run HoldWake; live: no 'Parked: waiting for you' longer than one poll in an earned run"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/bot/boardmode.go"
  - "internal/questboard/sm_reason.go"
  - "internal/bot/outcome_hold_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/paladin-act2-build-gates-2026-12-20.md D9 and card 5 (V: the demonstrated stop of both earned Act 2 runs, seeds 2800 and 3800, m4-act2-status). Offline read of the hold code first (file names above are the starting point, UNVERIFIED; correct owns after reading), decide whether it is still on main, then a test that fails on the stall and a wake condition from data. Not a gate change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Offline read recorded in the result: still on main yes or no, with the file and line
- [ ] #2 Unit: a Parked hold after a merc revive or town trip has a wake condition and the board resumes (test fails before the fix)
- [ ] #3 Two-build test: Paladin and Sorceress hold, same wake rule
<!-- AC:END -->
