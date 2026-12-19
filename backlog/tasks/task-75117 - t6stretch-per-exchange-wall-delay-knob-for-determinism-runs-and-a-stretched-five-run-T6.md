---
id: TASK-75117
title: 't6stretch: per-exchange wall delay knob for determinism runs and a stretched five-run T6'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T17:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69044000
card: "t6stretch"
branch: agent/sctail
lane: next
verified: U
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/client_test.go"
  - "docs/probes/sr-p5-t6-stretch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F1: the green T6 ran 13-15 s wall in Blood Moor at clvl 2 with autoloot off, so it could not exercise most wall-clock paths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 D2DCTL_DELAY_MS sleeps that long after every exchange, off by default, unit test with a fake clock
- [ ] #2 five same-seed runs, 60000 ticks, autoloot on, one run with the delay set so it lasts over 10 wall minutes, one pinned to one core: identical checkpoints or the first divergence named with file and line
- [ ] #3 the record says which bot activities the run contained (areas, deaths, town trips, link waits), from the logs
<!-- AC:END -->
