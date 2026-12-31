---
id: TASK-76228
title: 'rebootrb: reboot runbook fixes (bootstrap from fresh main, LANESUP_APP_BIN source)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T16:03:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69409000
card: "rebootrb"
no_milestone: "ops process fix"
lane: next
verified: U
owns:
  - "docs/process/lane-supervisor.md"
  - "local.env.example"
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings from the 2026-12-31 worker-host reboot (coordinator OK 09:25). Done when both runbook gaps are fixed and tested.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Runbook bootstrap step runs from a fresh origin/main worktree (or fetches first), not the stale main checkout
- [ ] #2 LANESUP_APP_BIN comes from local.env or the d2-lanewatch unit; local.env.example and runbook name it; post-reboot check no longer warns
- [ ] #3 supervise_test.sh passes; tools/preflight-local.sh clean
<!-- AC:END -->
