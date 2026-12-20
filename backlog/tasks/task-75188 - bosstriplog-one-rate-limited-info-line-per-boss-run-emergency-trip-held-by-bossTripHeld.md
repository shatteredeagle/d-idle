---
id: TASK-75188
title: >-
  bosstriplog: one rate-limited info line per boss-run emergency trip held by
  bossTripHeld
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T22:29:00Z'
updated_date: '2026-12-20T23:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69103000
card: "bosstriplog"
branch: agent/bosstriplog
lane: next
ship: on
evidence: "go test -count=1 -p 1 -run TestBoss ./internal/bot; go test on the worker host (nice) -count=1 -p 1 ./internal/bot; GOOS=windows go vet didlebundle+didleupdate"
result: "merged, not verified live: one rate-limited info line per held boss-run emergency trip; behaviour unchanged (bossTripHeld kept as a bool wrapper, existing tests untouched). The purse rule is unreachable through tripDue in tests, so it is tested by calling the hold directly."
verified: U
owns:
  - "internal/bot/goal.go"
  - "internal/bot/goal_bossgold_test.go"
  - "internal/bot/runner.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Boss-run emergency trips held by bossTripHeld are invisible in logs; log one rate-limited line with the rule so the live count per rule can be compared with cancels. runner.go owned for one atomic field.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit tests (Sorceress and Paladin): each rule held logs exactly one line with the right rule/bossLifePct/heroLifePct/gold; a second hold within 10 s of the fake clock logs none, after 10 s logs again
- [x] #2 No hold, no line
- [x] #3 Behaviour identical: existing bossgold tests unchanged and green
- [x] #4 go vet + go test internal/bot, preflight-local clean, GOOS=windows vet clean
- [ ] #5 LIVE (lane-lab, reads only): grep 'boss trip held' in arms on the next binary, count per rule vs 'boss run cancelled from outside'
<!-- AC:END -->
