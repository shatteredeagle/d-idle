---
id: TASK-75196
title: 'act2datacheck: offline id cross-check tests for the Act 2 data (waypoints, town levels, quest consts, area names)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:01:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69110000
card: "act2datacheck"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/nav ./internal/plandata (TestAct2IdsAgree)
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/nav/act2datacheck_test.go"
  - "internal/plandata/act2datacheck_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-data-nav-2026-12-20.md section 5 card 1 (G1, G7). Tests only: assert wpLevels equals areas.json waypoints_by_act, town_by_act equals town.Acts[].TownLevel, the Act 2 consts in quest and task agree, and every Act 2 area in the transitions has a name; catches the Act 3 and 5 drift now.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Test: the four assertions pass on main or the failing id is named in the result and carded
- [ ] #2 Test covers Act 2 and, as a read-only check, flags (not fixes) Act 3 and 5 drift
- [ ] #3 No data edit in this card; a mismatch becomes its own card
<!-- AC:END -->
