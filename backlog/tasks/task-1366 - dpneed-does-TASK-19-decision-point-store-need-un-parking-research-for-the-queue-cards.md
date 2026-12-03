---
id: TASK-1366
title: >-
  dpneed: does TASK-19 (decision-point store) need un-parking? research for the
  queue cards
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:13:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 644000
card: "dpneed"
no_milestone: "one-off research for the coordinator"
branch: agent/dpneed
lane: next
owns:
  - "docs/research/dp-store-need-2026-11-30.md"
exclusive: []
contracts: []
result: "docs/research/dp-store-need-2026-11-30.md: the store is built and wired (internal/decide, 9 call sites, ladder.enabled 0); recommendation keep TASK-19 parked, detach TASK-108 and TASK-115 from it, one small store slice (late answer after fade) for qqueue, drop qdensity. Docs only, not verified live."
evidence: "docs/research/dp-store-need-2026-11-30.md sections 1 to 5"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the user asked whether TASK-19 should be un-parked. Done when: the doc answers it from the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc answers what TASK-108 and TASK-115 need from the store, dial/loadout coverage, minimal slice and a recommendation
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: none (docs only, nothing run)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
