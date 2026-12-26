---
id: TASK-75912
title: 'cpureserve: reserve a CPU share on the worker host for lab arms in the night window (systemd slices/cpuset, owner applies) (ops repo)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T16:09:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69412000
card: "cpureserve"
no_milestone: "ops hygiene"
branch: agent/cpureserve
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ops repo branch agent/cpureserve-ops: systemd unit files (slice for arms with a reserved AllowedCPUs set, slice for the merge worker and other projects' builds), a night-window timer/script that switches the reservation 23:00-07:00 EST, an apply script for the owner (pkexec bash), a rollback script, a dry-run mode that prints what it would do; no change applied by the agent
- [ ] #2 shell tests next to the scripts (generated unit text, cpuset arithmetic, window logic with a fake clock); documented in docs/ (ops repo) with the owner's apply line and rollback; ready for owner apply, tip in the result
<!-- AC:END -->
