---
id: TASK-76126
title: 'testflake17: fix flaky test group 17 of ops tools/tests/test_merge_sh.sh'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:39:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: low
ordinal: 69505000
card: "testflake17"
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
Problem (2026-12-28): group 17 of tools/tests/test_merge_sh.sh in the ops repo passes alone but gave 3 FAIL in a second run under load: docs-only exit, C++ full path, shell-only skip text. Fix: find the load or ordering dependence (shared temp state, timing, ports) and make it deterministic. Done proves: 10 consecutive runs under artificial load pass. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Root cause of the group 17 flake identified and fixed (ops repo)
- [ ] #2 10 consecutive runs under load pass
<!-- AC:END -->
