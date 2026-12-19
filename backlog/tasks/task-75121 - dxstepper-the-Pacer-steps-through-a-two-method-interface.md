---
id: TASK-75121
title: 'dxstepper: the Pacer steps through a two-method interface'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-8
dependencies:
  - TASK-75120
priority: medium
ordinal: 69048000
card: "dxstepper"
branch: agent/dxstepper
lane: next
verified: U
owns:
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "internal/d2denv/env.go"
  - "internal/d2denv/freeze.go"
  - "internal/d2dcombat/rig.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 3, NOW, 3 h, Sonnet. Core pacer files ride along. Off-switch: plain revert. d2denv/env.go is also named by runendsave: do not run both branches at once. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pacer.C becomes Stepper (Step(ctx,n), Clock(ctx)); *d2dctl.Client satisfies it by compile-time assertion; callers unchanged in behaviour
- [ ] #2 a test fake stepper runs the same script with Chunk 1 and Chunk 50: same virtual time at every Sleep return, Watch and AfterGame callbacks in the same order and instants (at most one chunk late), the carry rule after a restart and the error path
- [ ] #3 no wall-clock ceiling in the test (fake clock or injected sleep)
- [ ] #4 result line says refactor, no behaviour change, not a live check
<!-- AC:END -->
