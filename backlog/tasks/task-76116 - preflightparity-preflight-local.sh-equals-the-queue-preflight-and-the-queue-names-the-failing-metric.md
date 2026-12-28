---
id: TASK-76116
title: 'preflightparity: preflight-local.sh equals the queue preflight and the queue names the failing metric'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:36:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69495000
card: "preflightparity"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: next
verified: U
owns:
  - "tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): tools/preflight-local.sh passes but the queue preflight fails. PR #4578 cost about 40 minutes and three failed attempts; the queue said only 'makes a metric worse' with no metric or card name; causes were lane_mismatch and dead_dependency, which only appear after the queue's fold_done. Fix: (a) preflight-local.sh simulates fold_done (auto_done.py fold) and re-runs the hygiene delta against origin/main; (b) it checks that every changed card carries the branch key; (c) the queue failure message names the failing metric and card. The queue half and auto_done.py live in the ops repo. Done proves: a branch with a dead_dependency or lane_mismatch fails preflight-local.sh locally, and the queue message names metric plus card. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/preflight-local.sh runs the fold simulation and the hygiene delta, with a test using a dead_dependency and a lane_mismatch fixture
- [ ] #2 preflight-local.sh fails a card without the branch key
- [ ] #3 Queue failure text names the failing hygiene metric and card (ops repo, owner hand merge)
<!-- AC:END -->
