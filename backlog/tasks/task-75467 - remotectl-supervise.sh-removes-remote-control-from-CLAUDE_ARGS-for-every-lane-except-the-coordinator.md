---
id: TASK-75467
title: 'remotectl: supervise.sh removes --remote-control from CLAUDE_ARGS for every lane except the coordinator'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T23:20:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69251000
card: "remotectl"
no_milestone: "coordinator 2026-12-22: lane-lab inherited CLAUDE_ARGS=--remote-control didle-coordinator"
branch: agent/remotectl
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: supervise.sh effective_args removes --remote-control <s> and --remote-control=<s> for every lane except the coordinator; supervise_test.sh has two new cases (fails on the old script, V); not verified live.
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner restarts a non-coordinator lane from a shell that has CLAUDE_ARGS=--remote-control: the lane session does not appear as a second coordinator in the app"
started: 2026-12-22
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
exclusive: []
contracts: []
evidence: "bash tools/lanes/supervise_test.sh: ok; same test fails on the old script; merge 9b13f645a9 of agent/remotectl on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 supervise.sh effective_args drops --remote-control <s> and --remote-control=<s> for every lane except coordinator; supervise_test.sh covers a lane with CLAUDE_ARGS set (fails on the old script)
- [ ] #2 Live check: owner restarts a non-coordinator lane from a shell that has CLAUDE_ARGS=--remote-control: the lane session does not appear as a second coordinator in the app (live check)
<!-- AC:END -->
