---
id: TASK-75139
title: 'dxsetupfile: scenario set-up by file at start, beside the lab verbs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:12:00Z'
labels:
  - bot
  - feature
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75136
priority: medium
ordinal: 69066000
card: "dxsetupfile"
branch: agent/dxsetupfile
lane: next
verified: U
owns:
  - "cmd/d2scenario/emit.go"
  - "cmd/d2scenario/emit_test.go"
  - "internal/scenario/d2dargs.go"
  - "internal/scenario/d2dargs_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 18, 8 h. Off-switch: the env value. Depends on dxlabcut. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 an emitter turns a row's pre block into the engine's scenario format (d2d.scenario/1: integers and strings only) for the operations the fork runner has (goto, spawn, give, set level, stat, points, gold, quest, merc, object); an operation it cannot express fails naming the row and the operation
- [ ] #2 D2SCEN_SETUP=file makes the runner start d2d with --scenario <file> and the socket and skip the set-up phase's verbs; default stays verbs; both argument lists are covered by d2dargs tests and by effcfg
- [ ] #3 five rows of different kinds run both ways on the lab binary: the journal after the start mark is equal or the first difference is named; writes after start: 0 in both
- [ ] #4 tests against two builds where the row has a class (default Sorceress and one other)
<!-- AC:END -->
