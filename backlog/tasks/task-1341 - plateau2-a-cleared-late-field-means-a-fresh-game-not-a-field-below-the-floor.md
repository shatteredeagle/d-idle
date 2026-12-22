---
id: TASK-1341
title: 'plateau2: a cleared late field means a fresh game, not a field below the floor'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T03:49:00Z'
updated_date: '2026-11-30T04:26:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 634000
card: "plateau2"
branch: agent/plateau2
lane: next
ship: on
evidence: offline Pick test TestClearedWindowFieldsMeanAFreshGameNotAStaleField (Paladin, Sorceress); lab rerun pending
wireframe: n/a
result: "windowExcluded counts a cleared field up to Floor levels past its window (plan.go, one rule, no plan data change): Sorceress clvl 22 with Catacombs 2-4 cleared now gets a fresh game instead of Tamoe Highland; Paladin already refused. Tests: go test -p 1 ./internal/bot -run Plateau and the whole package on the worker host. Offline only, not verified live (lab rerun pending)."
owns:
  - "internal/bot/plan.go"
  - "internal/bot/levelplateau_test.go"
  - "docs/levelplan3.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the played-clone Paladin and the other classes fell to fields far below their level once the late fields were cleared once. Done when a cleared window field means a fresh game, never a stale field.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 windowExcluded counts a cleared field up to Floor levels past its window; regression test on two classes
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
