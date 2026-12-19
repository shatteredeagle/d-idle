---
id: TASK-75107
title: 'brokeadmit: the admission area guard still refuses on the road life floor when the broke route waive fires'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T05:51:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69036000
card: "brokeadmit"
branch: agent/board-1219b
lane: next
verified: U
owns:
  - "internal/admit/admit.go"
  - "internal/admit/admit_test.go"
  - "internal/bot/admission.go"
  - "internal/bot/admission_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot finding on TASK-75106: internal/admit/admit.go:148-149 refuses on rd.MinMaxLife with the same wording as the RB6186 stall log (life N needed for the X road, max life M); areaGuardWhy reaches it via routeguard.go:225 -> admitEnter -> admit.MayEnter; admitView (internal/bot/admission.go:41) waives only HasTP. brokestall (TASK-75106) fixes the walk/leave side only. The RB6186 replay waits for this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 admitView passes the broke-waive state so admit.MayEnter skips the road life floor (rd.MinMaxLife) when brokeRouteWaived fires; the level floor stays enforced
- [ ] #2 two-build test (Paladin and Sorceress): refused without the waive, admitted with it
- [ ] #3 replay of the frozen seed RB6186 passes clvl 20 without the 60-virtual-minute stall (lane-lab, earned run, writes after start 0), or the card says not verified live
<!-- AC:END -->
