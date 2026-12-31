---
id: TASK-75188
title: >-
  bosstriplog: one rate-limited info line per boss-run emergency trip held by
  bossTripHeld
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T22:29:00Z'
updated_date: '2026-12-26T07:41:00Z'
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
evidence: "go test -count=1 -p 1 -run TestBoss ./internal/bot; go test on the worker host (nice) -count=1 -p 1 ./internal/bot; GOOS=windows go vet didlebundle+didleupdate; cleanup 2026-12-20: kept Verify, merged 2026-12-20 18:00, after the running arms RT6186-RT6188 (pin fb48b7cfa, started 17:26) were pinned; the next night arms are the first to carry it.; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 31 arms, none FAIL; e.g. arm SXNC26403 seed 6403 pin 72b6c347d5 (merge is an ancestor, Earned, writes after start 0), count 26, first at virtual minute 160"
result: "merged, mechanism verified live by the assert evaluator: one rate-limited info line per held boss-run emergency trip; behaviour unchanged (bossTripHeld kept as a bool wrapper, existing tests untouched). The purse rule is unreachable through tripDue in tests, so it is tested by calling the hold directly."
verified: live
owns:
  - "internal/bot/goal.go"
  - "internal/bot/goal_bossgold_test.go"
  - "internal/bot/runner.go"
exclusive: []
contracts: []
live_check: "First arm on a pin containing bosstriplog (merge c37275e4cd): one \"boss trip held\" line per held emergency trip per boss run, at most one per 10 s."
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
- [x] #5 LIVE (lane-lab, reads only): grep 'boss trip held' in arms on the next binary, count per rule vs 'boss run cancelled from outside'
<!-- AC:END -->
