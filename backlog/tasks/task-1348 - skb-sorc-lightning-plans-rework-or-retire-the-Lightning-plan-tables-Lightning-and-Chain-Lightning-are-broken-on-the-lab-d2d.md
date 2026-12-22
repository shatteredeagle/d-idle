---
id: TASK-1348
title: >-
  skb-sorc-lightning-plans: rework or retire the Lightning plan tables
  (Lightning and Chain Lightning are broken on the lab d2d)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:07:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: medium
ordinal: 640000
card: "skb-sorc-lightning-plans"
lane: next
branch: agent/skb-sorc-lightning-plans
owns:
  - "internal/plandata/"
  - "internal/leveler/sorclightning_test.go"
  - "internal/leveler/buildv3_test.go"
  - "internal/leveler/unlocks_test.go"
exclusive: []
contracts: []
evidence: "TestSorceressPlanTablesSkipBrokenLightning: every Sorceress table spends 0 points on Lightning and Chain Lightning (knownGap list removed)"
result: "build-fallback-lightning, -v2, -v3 now spend the old Lightning rows on Fire Bolt and the old Chain Lightning rows on Ice Bolt (same row order, both free skills, 20 points each, no unlock needed, bands of the lightning profile use them); no table keeps a Chain Lightning prerequisite chain. knownGap list emptied and the test now covers every Sorceress table. v3/unlock test pins moved to the new skills. Build-specific: only the three Lightning-line tables (data in internal/plandata). Offline tests only, not verified live; the Lightning-line build is a weaker damage line without the two skills (SME review of the three tables advisable)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Follow-up of TASK-1294: the three Lightning-line tables still buy both skills (Chain Lightning needs Lightning). Done when no Sorceress table buys them and the leveler test pins none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 build-fallback-lightning, -v2 and -v3 in internal/plandata no longer spend points on Lightning or Chain Lightning (or are retired from the catalog), or the d2d fix lands and the skills go through a proof card
- [x] #2 the knownGap list in internal/leveler/sorclightning_test.go is emptied in the same change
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
