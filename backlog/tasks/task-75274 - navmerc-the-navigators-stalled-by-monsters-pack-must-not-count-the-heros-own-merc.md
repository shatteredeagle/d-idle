---
id: TASK-75274
title: >-
  navmerc: the navigator's stalled-by-monsters pack must not count the hero's
  own merc
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T11:28:00Z'
updated_date: '2026-12-21T12:09:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69159000
card: "navmerc"
branch: agent/navmerc
lane: next
ship: on
evidence: "SXC3011 after game age 2400: 301 'nav stalled by monsters, yielding' lines, 164 name ONLY class 271 (the hero's own merc, alive at all 301 moments), 25 name 271 among others; 9,772 nav.trace stall, 118 'fight stall: breaking the action', invariant fight-stall 89; 0 Andariel attempts at clvl 20 (arm pin ca943f4844)"
result: "merged, not verified live. packNear (internal/nav/walk.go) now skips merc-class units (d2.IsMercClass), so the hero's own merc no longer triggers a stall yield; hostile monsters next to it still count (test internal/nav/packmerc_test.go, Sorceress 271 and Paladin 359 fixtures). Checked: go vet, go test -count=1 -p 1 ./internal/nav ./internal/bot on the worker host, GOOS=windows vet."
verified: U
owns:
  - "internal/nav/walk.go"
  - "internal/nav/packmerc_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lever freeze (owner 2026-12-20): no knob. Named failure: yields to a fight on the hero's own merc. Metric: 'nav stalled by monsters, yielding' lines per walk and fire-arm Andariel attempts (before: 301 yields in C3011 after age 2400, 164 merc-only). Review 14 days after merge. Choice: class test (IsMercClass), not FindMerc ID, so every merc-class unit is skipped (same rule FindMerc uses; the owner words are 0/0, U for summons which are NOT excluded).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 packNear skips a living merc-class unit (d2.IsMercClass): merc alone gives an empty pack, merc + hostile gives only the hostile; tested for a Sorceress (271) and a Paladin (359) fixture
- [x] #2 go vet and go test -p 1 of internal/nav and internal/bot pass; GOOS=windows vet line and tools/preflight-local.sh clean
- [ ] #3 LIVE (lane-lab): earned run shows fewer 'nav stalled by monsters, yielding' lines per walk and fire-arm Andariel attempts
<!-- AC:END -->
