---
id: TASK-75933
title: 'agentttl: agentrun.sh kills its TTL watchdog sleep on job exit, agentreap.sh kills it on reap (570 orphan sleeps)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T21:24:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: low
ordinal: 69417000
card: "agentttl"
no_milestone: "ops hygiene, low priority"
branch: agent/agentttl
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "start and end a job through agentrun.sh and show no sleep <ttl> process left under the user manager"
started: 2026-12-26
owns:
  - "tools/agentrun.sh"
  - "tools/agentreap.sh"
  - "tools/agentrun_test.sh"
  - "tools/agentreap_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Finding from the coordinator: about 570 orphan sleep processes (TTL 20000-60000 s, ages 6400 s to 13 days) stay under systemd --user when a job ends or is reaped before its TTL. Done when no sleep outlives its job or its reap; an existing orphan clean-up is out of scope.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 agentrun.sh kills its TTL watchdog sleep when the job exits
- [ ] #2 agentreap.sh kills the watchdog of a reaped entry
- [ ] #3 shell tests prove both with a process-count check
- [ ] #4 Live check: start and end a job through agentrun.sh and show no sleep <ttl> process left under the user manager (live check)
<!-- AC:END -->
