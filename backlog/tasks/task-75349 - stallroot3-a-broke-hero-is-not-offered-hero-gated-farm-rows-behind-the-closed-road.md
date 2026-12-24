---
id: TASK-75349
title: 'stallroot3: a broke hero is not offered hero-gated farm rows behind the closed road'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T13:38:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69211000
card: "stallroot3"
no_milestone: "bug fix on main"
branch: agent/stallroot3
lane: next
verify: live
verified: U
result: "merged, not verified live. Root cause (V, read of the SXQD6110 bot log and the picker code): the poverty farm of a hero with no scroll took Pit Level 2, a hero-gated farm-band row (Plan.Gated) that allPlanSteps did not list, so homeBandArea and beyondClosedRoad never excluded it; Plan.Pick added it, the walk crosses the closed Underground Passage and was refused each time. Fix: allPlanSteps includes the gated rows. Test TestBrokeHeroIsNotOfferedGatedFarmRowsBehindTheClosedRoad. Not goal.go."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a Sorceress at clvl 18+ with no scroll and under 190 gold farms a field it may walk (no 'route guard (no town portal for the underground_passage road)' loop, no 'campaign stalled' exit)"
evidence: "merge 9c40f1ff5e of agent/stallroot3 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
owns:
  - "internal/bot/povertyfarm.go"
  - "internal/bot/stallroot3_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go test ./internal/bot -run TestBrokeHeroIsNotOfferedGatedFarmRowsBehindTheClosedRoad passes
- [ ] #2 Live check: a Sorceress at clvl 18+ with no scroll and under 190 gold farms a field it may walk (no 'route guard (no town portal for the underground_passage road)' loop, no 'campaign stalled' exit) (live check)
<!-- AC:END -->
