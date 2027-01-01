---
id: TASK-76228
title: 'rebootrb: reboot runbook fixes (bootstrap from fresh main, LANESUP_APP_BIN source)'
status: Done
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
serves: "infra"
branch: agent/rebootrb
no_milestone: "ops process fix"
lane: next
verified: U
owns:
  - "docs/process/lane-supervisor.md"
  - "local.env.example"
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/reboot-runbook.md"
  - "tools/lanes/bootstrap.sh"
  - "tools/lanes/bootstrap_test.sh"
  - "backlog/tasks/task-76252 - rebootrb2-reboot-runbook-cheat-sheet-runs-from-the-coordinator-worktree-names-LANESUP_COORD_DIR-and-LANESUP_APP_BIN.md"
exclusive: []
contracts: []
result: "No bootstrap.sh exists; runbook section added (fresh worktree, fetch first). supervise.sh now also reads LANESUP_APP_BIN from the coordinator checkout's local.env; local.env.example names it. Offline verified, not verified on a real reboot."
evidence: "bash tools/lanes/supervise_test.sh ok; tools/preflight-local.sh"
updated_date: '2027-01-01 04:07'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings from the 2026-12-31 worker-host reboot (coordinator OK 09:25). Done when both runbook gaps are fixed and tested.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Runbook bootstrap step runs from a fresh origin/main worktree (or fetches first), not the stale main checkout
- [x] #2 LANESUP_APP_BIN comes from local.env or the d2-lanewatch unit; local.env.example and runbook name it; post-reboot check no longer warns
- [x] #3 supervise_test.sh passes; tools/preflight-local.sh clean
<!-- AC:END -->
