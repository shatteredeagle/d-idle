---
id: TASK-1333
title: 'fam-vaulttabs: vault tabs build family (parent of the tab, shop, cube cards)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-11-30T00:20:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-5
dependencies: []
priority: medium
ordinal: 629000
card: "fam-vaulttabs"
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

Why: umbrella for the vault tabs, shop and cube cards (parent_task_id TASK-1333); the children carry the work. Done when: every child card is Done or Deferred with a reason.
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
bclean-proposed1 2026-12-20: kept open: every child is Done except TASK-1328 vaultclear (Verify, not run on a sandbox); closes when TASK-1328 closes. Code lane label fixed lane-ops -> lane-bot (internal/vault); lane later.
<!-- SECTION:NOTES:END -->
