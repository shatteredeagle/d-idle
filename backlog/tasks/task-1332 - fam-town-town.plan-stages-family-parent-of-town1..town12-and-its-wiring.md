---
id: TASK-1332
title: 'fam-town: town.plan stages family (parent of town1..town12 and its wiring)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-11-30T00:19:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 628000
card: "fam-town"
branch: agent/backlogutil
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
ship: on
evidence: umbrella card, children carry the work
wireframe: n/a
owns:
  - "backlog/"
exclusive: []
contracts: []
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: umbrella for the town.plan stage (town1..town12) cards (parent_task_id TASK-1332); the children carry the work. Done when: every child card is Done or Deferred with a reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 all child cards Done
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: open children: TASK-757, 763, 972 To Do (764 and 765 Deferred). Code lane label fixed lane-ops -> lane-bot (internal/town); lane later.
<!-- SECTION:NOTES:END -->
