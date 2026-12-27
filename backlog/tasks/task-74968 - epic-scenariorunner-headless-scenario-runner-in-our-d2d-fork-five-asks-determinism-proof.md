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
branch: agent/board-1227b
lane: now
verified: U
result: "epic open (state 2026-12-20, backlog cleanup): T1, T2, T3, T5 green (docs/probes/sr-p5-proof.md), T4 day two green (TASK-75109, sr-p5-t4-day2.md), T6 green on main to tick 12252 (TASK-75108, sr-p5-t6-rerun2.md), T7 partial (MemorySanitizer never clean); reviews sr-p5-opus-review.md and sr-fable-review-2026-12-20.md. Open: sr-p6-split (owner decides any offer), srr3levels In Progress; sr-p3b-hashfix closed. Headless d2d, not an earned game run. Owner 2026-12-27: the app tier (ladder PR 5, --scenario for the headless app) stays in our fork for now, never opened or posted, no offer to the maintainer; the upstream ladder stands complete at PR 4 (#1238, #1239, #1245, #1309); #855 (original lockstep PR) closed by the owner 2026-12-27 without a comment."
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
