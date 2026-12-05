---
id: TASK-1893
title: 'stallwatch: scheduling-gap and nested-depth lines in the bot log'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: high
ordinal: 741893
card: "stallwatch"
no_milestone: "neo incident follow-up"
lane: next
verified: U
owns:
  - "internal/bot/stallwatch.go"
  - "internal/bot/stallwatch_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/neo-incident-2026-12-05.md. The Neo report suggested App Nap or CPU starvation; the log showed a logic loop instead. A cheap scheduling-gap line settles that question on the next report without ssh to the laptop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The bot loop logs sched: late tick when its own ticker is over 1 s late, with the gap, and nothing on a normal run (fake clock test)
- [ ] #2 A nested fight depth above 1 logs an invariant line once per episode
<!-- AC:END -->
