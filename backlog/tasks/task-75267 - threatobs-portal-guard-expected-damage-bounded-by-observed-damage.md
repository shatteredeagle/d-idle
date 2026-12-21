---
id: TASK-75267
title: 'threatobs: portal guard expected damage bounded by observed damage'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:55:00Z'
updated_date: '2026-12-21T17:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75247
priority: medium
ordinal: 69152000
card: "threatobs"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/threatobs
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/combat/... ./internal/resource/... (TestCastGuardObservedBound, TestHitTrail, TestPortalGuardObservedBoundTwoBuilds)
verified: U
result: "merged, not verified live: the cast guard estimate is capped by the life actually lost over the last 5 s once a hit was seen (resource.HitTrail, CastGuard.ObsDps); the static estimate is the prior before the first hit; no new knob, castGuardMode 0..3 unchanged; applied on the fighter safety path"
live_check: "lane-lab: refused portal casts per vh under 2 in the next arm group; deaths per arm not above control"
owns:
  - "internal/combat/fighter.go"
  - "internal/resource/castguard.go"
  - "internal/resource/castguard_test.go"
  - "internal/combat/castguardobs_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 9 and 4.1 item 3 (Sonnet, M, behaviour, R2 S5 as a data fix). Why: RN6181 log line 'expected damage 17,691 over 6.0 s' for a hero with 127 life (V), and 7 to 12 refused casts per virtual hour on lightning against 0.1 to 0.2 on fire (R2 pass over 4 logs; evidence E12-round3-probes.md, E4-failures.md). Metric: refused portal casts per virtual hour on lightning arms (7 to 12 now, target under 2) read on the panel2 fixed-age window. Needs panel2 (TASK-75247) for the reading. Freeze rule (R3 5.5): no new knob; any knob this card adds needs a named failure, the panel metric it moves, and a removal date at most 14 days out (knob becomes a constant or the card is reverted). Behaviour card: one behaviour change per arm group, read on its own lightning group; until an earned reading it is merged, not verified live. Removal line: castGuardMode values keep working; this card adds no knob; a reading later says which mode to delete.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The cast guard's expected damage is bounded by the damage observed over the last seconds; the static estimate is only a prior before the first hit; no new knob
- [x] #2 Rig: the RN6181 line (17,691 expected, life 127) no longer refuses when observed damage is under the life left; tested against two builds
- [ ] #3 Live check: R3 section 6.3 gate read on one lightning group (live run, lane-lab)
<!-- AC:END -->
