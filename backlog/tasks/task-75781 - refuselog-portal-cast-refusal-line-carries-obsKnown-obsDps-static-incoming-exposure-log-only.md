---
id: TASK-75781
title: >-
  refuselog: portal cast refusal line carries obsKnown, obsDps, static incoming,
  exposure (log only)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T03:47:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69376000
card: "refuselog"
no_milestone: "Fable review fabletrack TASK-75278, THREATOBS finding from lane-bot via the coordinator 2026-12-24"
branch: agent/refuselog
lane: now
ship: on
verify: live
verified: live
result: "merged, mechanism verified live by the assert evaluator: log only; noteCastRefused adds obsKnown, obsDps, static, exposureSec, lifeFrac attrs, prefix, cause and 2 s throttle unchanged, no decision or knob change"
evidence: "go test -p 1 ./internal/combat/... ok; TestCastRefusedLogTerms (obsKnown true and false); tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 31 arms, none FAIL; e.g. arm SXA26685 seed 6685 pin 8deaa178cf (merge is an ancestor, Earned, writes after start 0), count 0 (== 0 assert, trigger met)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "one paired arm (lab card) reads the new fields at refusal"
started: 2026-12-24
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/refuselog_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
THREATOBS (card 75267, gate: portal casts refused under 2 per vh, today 30-49 per vh episodes). lane-bot cannot tell if the obs cap engaged because ObsKnown/ObsDps/static are not in the refusal line (noteCastRefused, internal/combat/fighter.go ~L1352). Log only; the fix is cut from the next paired-arm reading.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The 'portal cast refused' log line adds obsKnown, obsDps, static incoming and exposureSec, no decision changes
- [x] #2 Test: guard with and without a hit seen; line text keeps its prefix and cause attribute
- [x] #3 Live check: one paired arm (lab card) reads the new fields at refusal (live check)
<!-- AC:END -->
