---
id: TASK-1364
title: 'routeban: ban check follows the waypoint hop'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:04:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 643000
card: "routeban"
branch: agent/routeban
lane: next
owns:
  - "internal/bot/goal.go"
  - "internal/bot/staletarget.go"
  - "internal/bot/geargate.go"
  - "internal/bot/routeban_test.go"
exclusive: []
contracts: []
result: "routeBan now skips a non-danger ban (crowd route ban, gate) on a hop the waypoint trip of travelTo jumps over (active waypoint, worth trying), as routeAllowed already did; a walk that really crosses the area, a ban after the jump and a death ban still block. Unit-tested for Sorceress and Paladin (TestRouteBanFollowsTheWaypointHop); not verified live."
evidence: "docs/research/sorc-clvl16-plateau.md finding 2 (branch agent/sorcplateau): 43 target skipped: the route crosses a banned area lines"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 routeBan ignores a non-danger ban on a hop the waypoint trip jumps; real walks stay banned; two classes tested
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
