---
id: TASK-74968
title: 'epic-scenariorunner: headless scenario runner in our d2d fork, five asks, determinism proof'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:33:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 68972000
card: "epic-scenariorunner"
no_milestone: "epic"
branch: agent/board-srcards
lane: now
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/epics/epic-scenariorunner.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-17. The five asks (plan section 2): (1) Driver interface in the runner, socket only in a fork adapter; (2) tick stepping with no wall clock; (3) scenario data file (JSON, d2d.scenario/1); (4) setup operations, only in the runner, sealed at tick 0; (5) event log and state hash at fixed ticks. Success test: two runs of one scenario give the same event log and state hash at fixed ticks; N=5 parallel runs identical. P1a kill test (card srp1a) returned GO. Children: sr-p0-merge, sr-p1b-clock, sr-p2-loader, sr-p3-hash, sr-p4-driver, sr-p5-proof, sr-p6-split. Lane-agnostic epic. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 two runs of one scenario give the same event log and state hash at fixed ticks; N=5 parallel runs identical (plan section 4 proof table P5, rows T1 to T5 green, T6 classified)
<!-- AC:END -->
