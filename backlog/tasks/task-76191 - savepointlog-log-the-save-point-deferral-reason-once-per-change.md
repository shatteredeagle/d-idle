---
id: TASK-76191
title: 'savepointlog: log the save point deferral reason once per change'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T14:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69532000
card: "savepointlog"
serves: "evidence"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/savepointlog
lane: next
verify: live
verified: offline
result: "merged, not verified live: savePointStep logs 'save point: deferred' reason=<r> once per reason change (state in loop.saveWhy)"
live_check: "a scenario row for TASK-1597 greps the log for 'save point: deferred.*corpse'"
started: 2026-12-30
owns:
  - "internal/bot/savepoint.go"
  - "internal/bot/savepoint_test.go"
  - "internal/bot/runner.go"
exclusive: []
contracts: []
evidence: go test -p 1 ./internal/bot -run SavePoint (TestSavePointDeferralLoggedOncePerReason, class 0 and 1)
updated_date: '2026-12-30 14:52'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 savePointStep logs 'save point: deferred reason=<r>' once per reason change
- [x] #2 unit test, fake clock, Sorceress and Paladin
- [ ] #3 Live check: a scenario row for TASK-1597 greps the log for 'save point: deferred.*corpse' (live check)
<!-- AC:END -->
