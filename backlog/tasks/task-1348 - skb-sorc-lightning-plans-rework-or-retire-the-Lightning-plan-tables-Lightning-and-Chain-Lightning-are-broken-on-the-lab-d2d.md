---
id: TASK-1348
title: 'skb-sorc-lightning-plans: rework or retire the Lightning plan tables (Lightning and Chain Lightning are broken on the lab d2d)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T13:07:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: medium
ordinal: 640000
card: "skb-sorc-lightning-plans"
lane: next
owns:
  - "internal/plandata/"
  - "internal/leveler/sorclightning_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Follow-up of TASK-1294: the three Lightning-line tables still buy both skills (Chain Lightning needs Lightning). Done when no Sorceress table buys them and the leveler test pins none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 build-fallback-lightning, -v2 and -v3 in internal/plandata no longer spend points on Lightning or Chain Lightning (or are retired from the catalog), or the d2d fix lands and the skills go through a proof card
- [ ] #2 the knownGap list in internal/leveler/sorclightning_test.go is emptied in the same change
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
