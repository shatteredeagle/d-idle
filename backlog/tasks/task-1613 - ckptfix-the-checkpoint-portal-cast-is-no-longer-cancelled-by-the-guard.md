---
id: TASK-1613
title: 'ckptfix: the checkpoint portal cast is no longer cancelled by the guard'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T06:38:00Z'
labels:
  - bot
  - bug
milestone: m-13
dependencies: []
priority: medium
ordinal: 731000
card: "ckptfix"
branch: agent/ckptfix
lane: next
ship: dark
verified: U
owns:
  - "internal/bot/checkpoint.go"
  - "internal/bot/checkpoint_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/combat/evidence_test.go"
  - "tools/provingground/scenarios/evidence.json"
exclusive: []
contracts: []
knob:
  - "bot.checkpointEnable"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Failing unit test first (two classes), then fix; bot.checkpointEnable stays default 0
- [ ] #2 evid.missile-dodge assert matches outcome before rule, with a test
- [ ] #3 Lab A/B (knob on vs off) shows the cast, retreat and return
<!-- AC:END -->
