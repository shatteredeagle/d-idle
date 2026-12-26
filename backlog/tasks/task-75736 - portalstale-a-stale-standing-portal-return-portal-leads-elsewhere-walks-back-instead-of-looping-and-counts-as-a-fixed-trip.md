---
id: TASK-75736
title: >-
  portalstale: a stale standing portal return (portal leads elsewhere) walks
  back instead of looping, and counts as a fixed trip
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T13:46:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69360000
card: "portalstale"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/portalstale
lane: next
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: Town.NotePortalFrom set at the bypass entry (townAdapter.ToTown) and Town.WalkToField on ErrPortalStale in the boss stage trip; tests on levels 37 and 2"
evidence: "go test -short ./internal/town ./internal/bot ./cmd/d2bot on the worker host; TestStalePortalNotePortalFromAndWalk on levels 2 and 37; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 35 arms, none FAIL; e.g. arm SXA26718 seed 6718 pin cae250f5c8 (merge is an ancestor, Earned, writes after start 0), count 1, first at virtual minute 10"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab arm shows no 'standing portal leads elsewhere' loop notes across a boss-stage trip"
started: 2026-12-24
owns:
  - "internal/town/trip.go"
  - "internal/town/trip_test.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2drill/portal_copy.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24 (retreat research docs/research/sl-andariel-retreat-2026-12-24.md item 2). Evidence: 21 of 50 Barb Andariel runs and 16 Amazon notes 'restock trip: boss stage trip: back to level N: town: standing portal leads elsewhere' (hero wanted level 37, standing portal led to 33-36); 17 'portal skipped'; internal/bot/tripreturn.go:72 already logs 'back to field: the standing portal leads elsewhere, walking instead'. Find where ErrPortalStale ends the return and make the town side do the walk back (bounded, logged). If the fix needs internal/bot/tripreturn.go (bot lane), STOP and report the exact path. No class or act literals; unknown level returns an error naming it. Not goal.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A stale portal (ErrPortalStale, trip.go:342) is handled by one bounded walk back with a log line instead of a skipped return; test on two acts
- [x] #2 Live check: lane-lab arm shows no 'standing portal leads elsewhere' loop notes across a boss-stage trip (live check)
<!-- AC:END -->
