---
id: TASK-75529
title: >-
  backfieldhero: Town.BackToField refuses a standing portal whose recorded
  source differs from the wanted level
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T10:09:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69291000
card: "backfieldhero"
no_milestone: "from the druidlev study, ranked fix 1 (hero half)"
branch: agent/backfieldhero
lane: next
evidence: "go test -p 1 ./internal/town ok (TestBackToFieldRefusesStandingPortalFromOtherLevel, MatchingPortalStillTaken; Sorceress+Druid); effcfg --app --check 91c76e41246d; merge c81830d94e of agent/backfieldhero on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 35 arms, none FAIL; e.g. arm SXA26685 seed 6685 pin 8deaa178cf (merge is an ancestor, Earned, writes after start 0), count 0 (== 0 assert, trigger met)"
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: BackToField returns ErrPortalStale (no click) when the recorded portalFrom differs from the wanted level, any level; hash 91c76e41246d unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Druid/Amazon rerun logs no 'wanted N, in M' landing after a walk home"
started: 2026-12-23
owns:
  - "internal/town/trip.go"
  - "internal/town/backtofield_stale_test.go"
  - "internal/town/town_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/druidlev-cause-2026-12-23.md (agent/druidlevstudy f3cc15c43f; V): Druid earned row SXDR6283 (VOID): after a walk home returnToField ran BackToField(9) and took a STALE standing town portal (id 805306369) that led to area 37 ('wanted 9, in 37'); six stale-portal landings in the run, the sixth on Andariel's floor, so the leveler killed Andariel path=leveler. returnfieldwalk (5c08489f61) does not cover it (no too_weak refusal). Keep the VOID judge (official.go:366). Open (U): whether the game keeps the town portal open after a walk home (same portal id in the unit table on two trips). Bot companion: card backfieldbot (trip-return walk-out when BackToField refuses).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 BackToField (internal/town/trip.go:386) refuses a standing portal whose recorded source area differs from the wanted level, for every level (not only portal-only ones), returning an error the caller treats as 'walk instead'; test on two classes
- [x] #2 effcfg --app --check reported (expected no move)
- [x] #3 Live check: an earned Druid/Amazon rerun logs no 'wanted N, in M' landing after a walk home (live check)
<!-- AC:END -->
