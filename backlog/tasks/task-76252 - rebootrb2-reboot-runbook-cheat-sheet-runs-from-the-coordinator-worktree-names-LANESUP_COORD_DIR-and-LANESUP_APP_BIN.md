---
id: TASK-76252
title: 'rebootrb2: reboot-runbook cheat sheet runs from the coordinator worktree, names LANESUP_COORD_DIR and LANESUP_APP_BIN'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T21:25:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69551000
card: "rebootrb2"
serves: "infra"
no_milestone: "ops process fix"
branch: agent/rebootrb2
lane: next
verified: U
owns:
  - "docs/process/reboot-runbook.md"
  - "tools/lanes/bootstrap.sh"
  - "tools/lanes/bootstrap_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings from the 2026-12-31 reboot, coordinator request. Done when the runbook matches what worked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cheat sheet runs bootstrap.sh from the coordinator worktree (the stale main checkout lacks it)
- [ ] #2 Runbook and bootstrap.sh check name LANESUP_COORD_DIR and LANESUP_APP_BIN (local.env)
- [ ] #3 bootstrap_test.sh passes; preflight clean
<!-- AC:END -->
