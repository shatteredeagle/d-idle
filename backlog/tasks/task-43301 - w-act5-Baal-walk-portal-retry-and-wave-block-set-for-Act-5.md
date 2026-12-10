---
id: TASK-43301
title: 'w-act5: Baal walk, portal retry and wave block set for Act 5'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T21:51:00Z'
labels:
  - bot
  - bot-fix
milestone: m-16
dependencies: []
priority: medium
ordinal: 41601000
card: "w-act5"
branch: agent/w-act5
lane: next
verified: U
owns:
  - "internal/boss/waves.go"
  - "internal/boss/act5.go"
  - "internal/boss/waves_test.go"
  - "internal/boss/sim_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Baal class 559 is waited for, never attacked; portal click retried every 2 s for 30 s
- [x] #2 wave block set (octagonal 63 of Baal) fought; stall raises ErrWaveStalled after 60 s
- [x] #3 effcfg hash bfaf8094fdc6 unchanged
<!-- AC:END -->
