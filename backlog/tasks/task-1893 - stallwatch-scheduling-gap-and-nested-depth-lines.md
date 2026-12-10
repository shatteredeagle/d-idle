---
id: TASK-1893
title: 'stallwatch: scheduling-gap and nested-depth lines in the bot log'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T19:40:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: high
ordinal: 741893
card: "stallwatch"
no_milestone: "neo incident follow-up"
lane: next
branch: agent/nestfight
verified: offline
evidence: "TestRetreatWalkDoesNotNestAFight (Paladin and Sorceress, fake clock): old code 8 nested walks and 0 attacks in 12 s, new code 1 and 9; per-package go test -p 1 combat nav input env gclock cmd/d2bot; tools/preflight-local.sh clean on agent/nestfight; lab crowd rows 1600-1603 showed no regression (retreat not triggered); live Neo case unproven"
owns:
  - "internal/bot/stallwatch.go"
  - "internal/bot/stallwatch_test.go"
  - "internal/bot/loop.go"
  - "internal/gclock/gclock_test.go"
  - "cmd/d2bot/adapters.go"
exclusive: []
contracts: []
result: "Verified offline, not live. internal/bot/stallwatch.go: a wall-clock watch goroutine logs sched: late tick (a 250 ms tick that is over 500 ms late, with the gap) and, once per episode, invariant: a nested fight was refused (Fighter.NestRefusals). Fake-time tests in stallwatch_test.go; nothing logs on a normal run. Fighter also logs combat fight start with depth and combat: nested fight refused."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md. The Neo report suggested App Nap or CPU starvation; the log showed a logic loop instead. A cheap scheduling-gap line settles that question on the next report without ssh to the laptop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The bot loop logs sched: late tick when its own ticker is over 1 s late, with the gap, and nothing on a normal run (fake clock test)
- [x] #2 A nested fight depth above 1 logs an invariant line once per episode
<!-- AC:END -->
