---
id: TASK-75923
title: 'stallv2: state-aware stall detector (30-60 virtual minutes, classes FROZEN/LIVELOCK/CHURN/POVERTY, dumps, RED-stalled) with replay over stored arms'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T18:42:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "stallv2"
no_milestone: "owner 2026-12-26: stallstop v2"
branch: agent/stallv2
lane: next
verified: U
owns:
  - "tools/provingground/stallreplay.py"
  - "tools/provingground/stallreplay_test.py"
  - "cmd/d2scenario/stall.go"
  - "cmd/d2scenario/stall_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request stallstop v2; see brief. Done when phase 1 table reported and phase 2 implemented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Phase 1: stallreplay.py replays stored arms over a window grid and reports fires, false fires, delay, classes
- [ ] #2 Phase 2: stall v2 in cmd/d2scenario with unit and replay tests
<!-- AC:END -->
