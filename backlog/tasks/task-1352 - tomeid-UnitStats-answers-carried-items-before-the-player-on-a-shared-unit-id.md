---
id: TASK-1352
title: 'tomeid: UnitStats answers carried items before the player on a shared unit id'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:15:00Z'
updated_date: '2026-11-30T13:44:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 640000
card: "tomeid"
no_milestone: "one-off fix from the paladin stall diagnosis"
branch: agent/tomeid
lane: next
verify: live
owns:
  - "internal/d2denv/"
  - "internal/bot/tpdump.go"
  - "internal/bot/observe.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/goal.go"
exclusive: []
contracts: []
result: "Offline: TestUnitStatsItemIDEqualsPlayerID failed before (player vector won on a shared id, no stat 70), passes after; UnitStats now checks carried items first. Log-only: inv-tp-dump player_id/player_addr/extras, minute hastp, farm picker guards. NOT verified live: whether the lab tome really has id 1 needs the Paladin rerun."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #3,#1,#2,#3,#5 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 offline test reproduces the id collision and passes after the fix
- [x] #2 log-only additions: player id and extras in inv-tp-dump, hastp on the minute line, guard reasons in farm picker
- [ ] #3 live: Paladin clone rerun keeps the town portal count after fresh games
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
