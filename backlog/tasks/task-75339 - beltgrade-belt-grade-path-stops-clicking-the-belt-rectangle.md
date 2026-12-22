---
id: TASK-75339
title: 'beltgrade2: belt grade path stops clicking the belt rectangle'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T22:59:00Z'
updated_date: '2026-12-21T23:39:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69205000
card: beltgrade2
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/lab-cards-2026-12-22
lane: next
ship: on
evidence: "go test ./internal/town ./internal/d2dtown (TestBeltGradeSkippedWhereNoPotionCanBeLifted, Sorceress+Paladin) LIVE READ 2026-12-22 (lane-lab): \"belt grade: could not move\" K3011 92, N3011 (pin d72a4124f4, before beltgrade2) 110, O3010 0, O6111 0, QD6111 0, QD6112 0 on pins 468f301b1e and 1b56ac3dd7."
verify: live
verified: offline
result: grade swap skipped on inputs that cannot lift a belt potion (d2d); legacy input unchanged; merged, not verified live
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab arm group: no more 'belt grade: could not move a potion out' lines; belt grade lines per arm drop to ~0"
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltfill.go"
  - "internal/town/town.go"
  - "internal/town/beltgrade_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on d2d a click on the belt rectangle lifts the worn belt, so the grade swap failed on every visit. Done when: an input with a belt drink skips the swap (one log line per visit) and the fill is unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 grade swap skipped where the input cannot lift a belt potion (Sorceress and Paladin test)
- [ ] #2 Live check: lane-lab arm group: no more 'belt grade: could not move a potion out' lines; belt grade lines per arm drop to ~0 (live check)
<!-- AC:END -->
