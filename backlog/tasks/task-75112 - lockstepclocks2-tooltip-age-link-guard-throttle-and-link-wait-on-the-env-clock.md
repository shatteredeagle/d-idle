---
id: TASK-75112
title: 'lockstepclocks2: tooltip age, link guard throttle and link wait on the env clock'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69041000
card: "lockstepclocks2"
branch: agent/sclockstep2
lane: next
verified: U
owns:
  - "internal/d2dsrc/tooltips.go"
  - "internal/d2dsrc/tooltips_test.go"
  - "internal/d2denv/linkguard.go"
  - "internal/d2denv/linkguard_test.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/world_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F4: tooltips.go:48, linkguard.go:49, world.go:282.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 no time.Now or time.Since in the three paths when the clock is a Pacer (test with a fake clock; wall mode unchanged)
- [ ] #2 a note in the card result says whether a link wait can happen under lockstep, with the log line or the fork line that decides it
<!-- AC:END -->
