---
id: TASK-75951
title: 'portalstep: name the step and the canceller on a failed d2d town portal try'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T03:33:00Z'
updated_date: '2026-12-27T04:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 69430000
card: "portalstep"
branch: agent/portalstep
result: "DIAGNOSTIC only, no behaviour change. 1124 of 1124 i/o timeout lines in doorbench-TRUST are a cancelled context (d2dctl forces the conn deadline into the past on ctx end), zero are real socket timeouts; the line did not say which step or who cancelled. Now: portal try errors name the step (key i, itemat, move, click) and d2dctl transport errors carry [cause: ...] of the cancelled ctx. Not verified live; the next arena run names the canceller. Owns widened (blanket allow): cmd/d2bot/d2dwire.go, internal/d2dctl/client.go, internal/d2dctl/ctxcause_test.go, cmd/d2drill/portal_copy.go (verbatim copy kept in step)."
evidence: "go test ./internal/d2dctl ./cmd/d2bot -run Portal ok; log tally of doorbench-TRUST bot logs"
lane: next
verified: U
owns:
  - "cmd/d2bot/d2dwire.go"
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/ctxcause_test.go"
  - "cmd/d2drill/portal_copy.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A failed portal try and a d2dctl transport error name the step and the cancelling cause; default behaviour unchanged
<!-- AC:END -->
