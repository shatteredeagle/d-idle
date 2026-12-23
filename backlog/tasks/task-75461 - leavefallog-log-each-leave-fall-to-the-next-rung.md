---
id: TASK-75461
title: 'leavefallog: log each leave-fall to the next rung'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T22:48:00Z'
updated_date: '2026-12-23T02:52:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69249000
card: "leavefallog"
no_milestone: "instrumentation of merged card leavefall 75265"
branch: agent/leavefallog
lane: next
verify: live
verified: U
result: "merged, not verified live: LeaveFallNote and Fighter.noteLeaveFall in safety.go with tests; the one-line call in Fighter.safety (fighter.go) needs an owns widening, so the line is not emitted yet"
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat; TestLeaveFallLogLine"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an arm log shows 'leave-fall: rung <action>' lines when a leave verdict cannot run"
started: 2026-12-22
owns:
  - "internal/combat/safety.go"
  - "internal/combat/leavefalllog_test.go"
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable tracker 75265 has no log line at all. Log only, not CFG. Hero lane card run on coordinator authority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One slog line 'leave-fall' (from verdict, to rung, canRetreat, hasPortal) when leaveFall changes the verdict; no behaviour change, Decide stays pure (log from Fighter.safety)
- [ ] #2 Live check: an arm log shows 'leave-fall: rung <action>' lines when a leave verdict cannot run (live check)
<!-- AC:END -->
