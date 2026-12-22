---
id: TASK-75425
title: 'beltskip: skip a unit whose click lifted the worn belt in later chores'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T18:47:00Z'
updated_date: '2026-12-22T23:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69233000
card: "beltskip"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/beltskip
lane: next
verify: live
verified: offline
result: "merged, not verified live: a belt box click that lifted the worn belt sets Town.beltLifts (one rectangle for every box); beltToPack and the grade-swap candidates skip it in later chores until ForgetBelt (called by the runner's forgetGame on every new game, goal.go:257) clears it with t.pulled. Sim Sorceress and Paladin: first chore unchanged, second FillBelt 0 clicks, one after ForgetBelt clicks again. No knob."
live_check: "a belt chore log shows no repeated lift of the same unit"
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/town.go"
  - "internal/town/beltfill.go"
  - "internal/town/beltskip_test.go"
exclusive: []
contracts: []
evidence: go vet ./internal/town; go test -p 1 -count=1 ./internal/town ok; GOOS=windows go vet ok
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-on of TASK-75417 beltlift (branch agent/beltlift, not on main). No knob.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A unit whose click lifted the worn belt is not clicked again in later chores
- [x] #2 Sorceress and Paladin: first chore unchanged, second FillBelt adds 0 lifts
- [ ] #3 Live check: a belt chore log shows no repeated lift of the same unit (live check)
<!-- AC:END -->
