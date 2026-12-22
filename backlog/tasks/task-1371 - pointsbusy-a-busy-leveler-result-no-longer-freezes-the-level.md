---
id: TASK-1371
title: 'pointsbusy: a busy leveler result no longer freezes the level'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T15:13:00Z'
updated_date: '2026-11-30T16:27:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 646000
card: "pointsbusy"
no_milestone: "small bug fix from the pal-seed12 deaths report"
branch: agent/pointsbusy
lane: next
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/pointsbusy_test.go"
  - "internal/leveler/leveler.go"
exclusive: []
contracts: []
result: "Leveler.Spend now returns ErrBusy; pointsStep treats it as not-a-failure (retry gap kept, no level freeze). go test -p 1 -run Points ./internal/bot, two classes; not verified live."
evidence: "TestPointsBusyDoesNotFreezeTheLevel (fails before the fix: busy counted as 3 failures)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: pal-seed12 deaths report: Leveler.Spend turned ErrBusy into nil, pointsStep counted it as a failed spend, 3 of them froze the level with 5 stat + 1 skill point unspent. Done when: busy is not a failure and points are spent on the next idle step.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A busy Leveler result is not a failed spend and never freezes the level
- [x] #2 Offline test, two classes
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
