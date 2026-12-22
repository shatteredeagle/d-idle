---
id: TASK-75453
title: 'econlinequiet: economy-stall invariant logs once, never while the runner is Paused'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T21:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69246000
card: "econlinequiet"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/economystall
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a frozen Paused arm logs no economy-stall lines, an active poor arm logs it once per episode"
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 economy-stall logs once per episode and again only on a state change or every N minutes, not every tick
- [ ] #2 No economy-stall line while the runner is Paused (f.paused, invariants.go:526); test, no class logic expected so one class is enough
- [ ] #3 Live check: a frozen Paused arm logs no economy-stall lines, an active poor arm logs it once per episode (live check)
<!-- AC:END -->
