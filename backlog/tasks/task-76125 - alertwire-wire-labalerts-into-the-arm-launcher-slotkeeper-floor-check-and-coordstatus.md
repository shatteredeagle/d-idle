---
id: TASK-76125
title: 'alertwire: wire labalerts into the arm launcher, slotkeeper floor check and coordstatus'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:39:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69504000
card: "alertwire"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): the disk floor in the arm launcher and slotkeeper reads ad hoc df calls, although labalerts (~/.local/bin/labalerts, Prometheus on the NAS host) already exposes the metric. Fix: the floor check reads labalerts, falling back to df if unreachable, and coordstatus shows the same output. Done after coordstatus exists. Done proves: the launcher refuses to start below the floor using the metric. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Arm launcher and slotkeeper floor check read the labalerts metric with a df fallback
- [ ] #2 coordstatus prints labalerts output
<!-- AC:END -->
