---
id: TASK-75746
title: >-
  kitrelaxlog: skip the kit relax step and its misleading log when
  town.beltTrigger is on
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T18:23:00Z'
updated_date: '2026-12-24T19:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69365000
card: "kitrelaxlog"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/kitrelaxlog
lane: next
verify: live
verified: offline
result: "merged, not verified live: relaxKit and its 'road floor is now' log are a no-op when town.beltTrigger is on; kept for beltTrigger 0. Test on paladin and sorceress."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an arm on defaults has no 'road floor is now' lines"
started: 2026-12-24
owns:
  - "internal/bot/kitrelax.go"
  - "internal/bot/kitrelax_test.go"
exclusive: []
contracts: []
evidence: go test -p 1 -run 'RelaxKit|BeltTrigger' ./internal/bot ok; go vet ./internal/bot
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-24 (slkitfloor doc docs/research/sl-kit-floor-2026-12-24.md, recommendation align). Under defaults (town.beltTrigger 1) kitWhyAt returns beltTriggerWhy before it reads the plan floor (internal/town route.go:273), so relaxKit (internal/bot/kitrelax.go:49) only logs 'route guard: kit self-heal: N healing potions < 3 ... the road floor is now 2' (135 lines in Necromancer arm SXN26708) and nothing reads the relaxed floor. Make relaxKit and its log a no-op when beltTrigger is on; keep route.kitRelaxMin as the beltTrigger 0 fallback. No admission.json change. If a path outside owns is needed STOP and report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 relaxKit and its log do nothing when town.beltTrigger is on; kept for beltTrigger 0; test on both
- [ ] #2 Live check: an arm on defaults has no 'road floor is now' lines (live check)
<!-- AC:END -->
