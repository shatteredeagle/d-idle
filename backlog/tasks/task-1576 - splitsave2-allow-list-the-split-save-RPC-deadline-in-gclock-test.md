---
id: TASK-1576
title: 'splitsave2: allow-list the split save RPC deadline in gclock test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T21:12:00Z'
updated_date: '2026-12-03T21:30:00Z'
labels:
  - bot
  - bug
milestone: m-14
dependencies: []
priority: medium
ordinal: 721000
card: "splitsave2"
branch: agent/splitsave2
lane: next
owns:
  - "internal/gclock/gclock_test.go"
exclusive: []
contracts: []
result: "internal/bot/splitlog.go uses context.WithTimeout for the d2d save-verb RPC deadline: a host-clock socket deadline like freeze.go, so it is allow-listed (1) in gclock_test.go, not routed through game time. Not live (test only)."
evidence: "go test ./internal/gclock passes"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNoNewDirectTimeCalls passes with a justified allow-list entry for internal/bot/splitlog.go
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
