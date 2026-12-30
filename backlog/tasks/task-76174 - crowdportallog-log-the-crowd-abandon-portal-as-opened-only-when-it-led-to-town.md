---
id: TASK-76174
title: 'crowdportallog: log the crowd-abandon portal as opened only when it led to town'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T02:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69523000
card: "crowdportallog"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/crowdportallog
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "telemetry only: no live check needed; E2 Sorceress rerun shows the corrected line"
started: 2026-12-29
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 log 46386-46392: the d2d portal failed ('did not lead to town') but loop.go:1079 logged 'crowd: walk abandoned, retreated and opened a portal' unconditionally. Telemetry fix only, no behaviour change. Part of TASK-76172 step 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 loop.go:1079 logs 'opened a portal' only when the portal led to town; otherwise it logs that the portal failed
- [ ] #2 Test for both outcomes; Paladin and Sorceress unaffected (telemetry only)
- [ ] #3 Live check: telemetry only: no live check needed; E2 Sorceress rerun shows the corrected line (live check)
<!-- AC:END -->
