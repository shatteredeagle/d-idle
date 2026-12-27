---
id: TASK-75962
title: 'reboot: owner runbook and tools/lanes/bootstrap.sh to restart coordinator and all lanes after a host reboot'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T14:34:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69437000
card: "reboot"
no_milestone: "ops tooling"
branch: agent/reboot
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner reads the cheat sheet; a dry-run of bootstrap.sh plan and check on the worker host prints a sane plan (no reboot is planned, nothing real is restarted)"
started: 2026-12-27
owns:
  - "docs/process/reboot-runbook.md"
  - "tools/lanes/bootstrap.sh"
  - "tools/lanes/bootstrap_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request via coordinator 2026-12-27 (p1): he cannot restart coordinator and lanes after a host reboot. Owns widened (blanket allow), files named in the card. Do NOT test by restarting anything real.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/process/reboot-runbook.md: one-page owner cheat sheet at top, then pre-reboot drain, what survives vs not, post-reboot ordered steps, failure modes
- [ ] #2 tools/lanes/bootstrap.sh plan|pre|post|check, dry-run default, --go to act, never reboots, no pattern kills, no secrets
- [ ] #3 tools/lanes/bootstrap_test.sh offline with fakes passes; docs/process/lane-supervisor.md points at the runbook
- [ ] #4 Live check: owner reads the cheat sheet; a dry-run of bootstrap.sh plan and check on the worker host prints a sane plan (no reboot is planned, nothing real is restarted) (live check)
<!-- AC:END -->
