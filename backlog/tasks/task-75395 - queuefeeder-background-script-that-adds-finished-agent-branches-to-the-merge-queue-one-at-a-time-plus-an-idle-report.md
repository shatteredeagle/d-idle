---
id: TASK-75395
title: 'queuefeeder: background script that adds finished agent/* branches to the merge queue one at a time, plus an idle report'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T17:38:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69231000
card: "queuefeeder"
no_milestone: "owner order 2026-12-22 never-stop plan (coordinator)"
branch: agent/queuefeeder
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: queue-feeder.sh and idle-report.sh with shell tests (fake mergeq) and owner doc; offline, not verified live (live box open)
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner starts the feeder under agentrun, one listed branch is added and merged"
owns:
  - "tools/queue-feeder.sh"
  - "tools/queue-feeder_test.sh"
  - "tools/idle-report.sh"
  - "tools/idle-report_test.sh"
  - "docs/process/queue-feeder.md"
exclusive: []
contracts: []
evidence: "bash tools/queue-feeder_test.sh; bash tools/idle-report_test.sh; merge b26fdff3aa of agent/queuefeeder on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/queue-feeder.sh reads a list file of agent/* branches and adds each to the merge queue one at a time: waits until the previous is merged or failed; skips the skip list (tapsafe, catanav, CFG-chain until released); never adds a branch whose worktree is dirty or whose preflight-local is not clean; logs; runs under tools/agentrun.sh
- [x] #2 tools/idle-report.sh prints minutes with zero running agents per lane from the queue log
- [x] #3 shell tests for both with a fake queue; docs/process/queue-feeder.md lists the owner steps (daemon restart is the owner's)
- [ ] #4 Live check: owner starts the feeder under agentrun, one listed branch is added and merged (live check)
<!-- AC:END -->
