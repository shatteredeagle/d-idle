---
id: TASK-76174
title: 'crowdportallog: log the crowd-abandon portal as opened only when it led to town'
status: Verify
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
verified: offline
result: "Verified live (Earned, writes after start 0, pin 6ee56c483d): telemetry only. The crowd-abandon line no longer says a portal was opened; it says a portal was cast (or that the cast failed when the fighter recorded it so), and the trip logs whether it led to town. No behaviour change."
live_check: "telemetry only: no live check needed; E2 Sorceress rerun shows the corrected line"
started: 2026-12-29
owns:
  - "internal/bot/loop.go"
  - "internal/bot/loop_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 -p 1 ./internal/bot (lab, ok 270s); TestCrowdAbandonLine; lab E2 Sorceress run 3607 (~/.cache/e2-out/c-arena.andariel.sorceress.from-earned-save-3607) bot.log L27319, L27332, L153541: new wording shown, old wording 0 times"
updated_date: '2026-12-30 02:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 log 46386-46392: the d2d portal failed ('did not lead to town') but loop.go:1079 logged 'crowd: walk abandoned, retreated and opened a portal' unconditionally. Telemetry fix only, no behaviour change. Part of TASK-76172 step 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loop.go:1079 logs 'opened a portal' only when the portal led to town; otherwise it logs that the portal failed
- [x] #2 Test for both outcomes; Paladin and Sorceress unaffected (telemetry only)
- [x] #3 Live check: telemetry only: no live check needed; E2 Sorceress rerun shows the corrected line (live check)
<!-- AC:END -->
