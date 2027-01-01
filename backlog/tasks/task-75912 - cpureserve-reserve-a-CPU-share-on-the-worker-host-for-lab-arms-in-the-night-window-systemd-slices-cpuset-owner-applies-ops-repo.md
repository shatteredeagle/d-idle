---
id: TASK-75912
title: >-
  cpureserve: reserve a CPU share on the worker host for lab arms in the night
  window (systemd slices/cpuset, owner applies) (ops repo)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T16:09:00Z'
updated_date: '2026-12-26T21:33:00Z'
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
result: "cpureserve written in the ops repo (branch agent/cpureserve-ops, tip c1aa9565c): slices d2-arms/d2-rest, window tick with game/Sunshine/gaming-mode guard, timers, owner-apply.sh (the one root step: cpuset delegation to the user manager), rollback, plan mode, 53 shell test checks pass, generated units pass systemd-analyze verify. NOT applied, NOT verified live; the effect on arm pace is unmeasured."
evidence: "bash tools/cpureserve/cpureserve_test.sh in the ops worktree (53 ok, 0 FAIL); cpureserve.sh plan and owner-apply.sh --dry --live printed the full plan with nothing written; systemd-analyze --user verify on the generated units is clean"
live_check: "after the owner applies (docs/cpureserve.md in the ops repo), one night's arm pace median in the window, target 14 or more (baseline mean 10.9, research A.7)"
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
- [x] #1 ops repo branch agent/cpureserve-ops: systemd unit files (slice for arms with a reserved AllowedCPUs set, slice for the merge worker and other projects' builds), a night-window timer/script that switches the reservation 23:00-07:00 EST, an apply script for the owner (pkexec bash), a rollback script, a dry-run mode that prints what it would do; no change applied by the agent
- [x] #2 shell tests next to the scripts (generated unit text, cpuset arithmetic, window logic with a fake clock); documented in docs/ (ops repo) with the owner's apply line and rollback; ready for owner apply, tip in the result
- [ ] #3 live: after the owner applies, one night's arm pace median in the window is 14 or more (pace samples as in research A.7)
<!-- AC:END -->
