---
id: TASK-75124
title: 'dxwirepin3: golden wire text for input, command, item and session verbs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75119
priority: medium
ordinal: 69051000
card: "dxwirepin3"
branch: agent/dxwirepin3
lane: next
verified: U
owns:
  - "internal/d2dctl/wire_input_test.go"
  - "internal/d2dctl/testdata/wire/input.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 6, NOW, 4 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 request text pinned for every method of families 8, 9, 10 and 19 (click, rclick, move, key, text, wheel, every cmd, buy, sell, waypoint, portal, pickup, menu choose, item and gold verbs, quest, labels, save, quit), table driven
- [ ] #2 reply blocks for the verbs that answer with data or a named refusal, parsed by the typed methods
- [ ] #3 the priming click rule (Kick before cmd move and cmd interact) is pinned as a sequence
- [ ] #4 no production file changes
<!-- AC:END -->
