---
id: TASK-75015
title: 'coordrc: coordinator always starts with Remote Control'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T02:30:00Z'
updated_date: '2026-12-18T03:02:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68994000
card: "coordrc"
no_milestone: "owner decision 2026-12-17: Remote Control always on for the coordinator only"
branch: agent/coordrc
lane: next
verified: "offline"
result: "merged, not verified live: supervise.sh adds --remote-control <coordinator session> for the coordinator only (LANESUP_NO_RC=1 opts out); supervise_test.sh proves it | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence"
evidence: "bash tools/lanes/supervise_test.sh: ok | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/coordinator-runbook.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-17.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 coordinator start carries --remote-control didle-coordinator once; other lanes unchanged; test proves it
<!-- AC:END -->
