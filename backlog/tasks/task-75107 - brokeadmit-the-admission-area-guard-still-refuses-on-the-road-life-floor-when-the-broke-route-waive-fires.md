---
id: TASK-75107
title: >-
  brokeadmit: the admission area guard still refuses on the road life floor when
  the broke route waive fires
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T05:51:00Z'
updated_date: '2026-12-19T06:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69036000
card: "brokeadmit"
branch: agent/brokeadmit
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): admission waive of the road life floor on the same knob path; offline tests (TestBrokeWaivedSkipsOnlyTheRoadLifeFloor) plus 689 waive fire lines in earned arms. AC3 (RB6186 replay) was lane-lab; the seed-6186 replays RK6186 and RK6186C ran on a pin with it. route.brokeWaiveMin dark knob (enable decision is the ledger row data/darklaunch/route.brokeWaiveMin.json, by_design with criteria). Original result: merged, not verified live. View.BrokeWaived (set by admitView from the broke waive, separate from HasTP) makes Rows.MayEnter skip rd.MinMaxLife; level floor and kit rows unchanged; default knob 0 unchanged. Build-specific data stays in internal/plandata/admission.json (minMaxLife per archetype). AC3 (RB6186 replay) is lane-lab."
evidence: "go test -p 1 ./internal/admit; go test -run 'Admit|Admission|Route|Broke|EarlyRoute' ./internal/bot (TestBrokeWaivedSkipsOnlyTheRoadLifeFloor, TestAdmissionBrokeWaiveCoversRoadLifeFloor); cleanup 2026-12-20: tests in internal/admit; arms RK6186, RK6186C; merge 4f58f2d082 (agent/brokeadmit)"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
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
- [x] #1 admitView passes the broke-waive state so admit.MayEnter skips the road life floor (rd.MinMaxLife) when brokeRouteWaived fires; the level floor stays enforced
- [x] #2 two-build test (Paladin and Sorceress): refused without the waive, admitted with it
- [ ] #3 replay of the frozen seed RB6186 passes clvl 20 without the 60-virtual-minute stall (lane-lab, earned run, writes after start 0), or the card says not verified live
<!-- AC:END -->
