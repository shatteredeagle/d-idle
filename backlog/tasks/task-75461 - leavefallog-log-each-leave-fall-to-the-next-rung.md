---
id: TASK-75461
title: 'leavefallog: log each leave-fall to the next rung'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:48:00Z'
updated_date: '2026-12-26T07:41:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69249000
card: "leavefallog"
no_milestone: "instrumentation of merged card leavefall 75265"
branch: "agent/board-1223c"
lane: next
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: LeaveFallNote and Fighter.noteLeaveFall in safety.go with tests, called from Fighter.safety (fighter.go:394); log only, no behaviour change"
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat; TestLeaveFallLogLine; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 34 arms, none FAIL; e.g. arm SXNC26404 seed 6404 pin 72b6c347d5 (merge is an ancestor, Earned, writes after start 0), count 4, first at virtual minute 31"
live_check: "an earned run logs 'leave-fall: rung <action>' lines when a leave verdict cannot run"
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
- [x] #2 Live check: an arm log shows 'leave-fall: rung <action>' lines when a leave verdict cannot run (live check)
<!-- AC:END -->
