---
id: TASK-76122
title: 'newcardinfer: new_task.py infers lane label, component and kind from --owns and warns on common mistakes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:38:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69501000
card: "newcardinfer"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "tools/backlog/new_task.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): card creation hit repeated mistakes: lane label vs component confusion, the leakcheck token the private host-name token inside a branch name, a missing --serves. Fix: new_task.py infers the lane label (tools/lanes/check.py --lane-of), component and kind from --owns paths, suggests them when omitted, and warns on those three mistakes. Done proves: tests in tools/backlog/test_new_task.py for each warning.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Lane label, component and kind are inferred from --owns when not given
- [ ] #2 Warnings for lane label used as component, leakcheck tokens in branch names and missing --serves, with tests
<!-- AC:END -->
