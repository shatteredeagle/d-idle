---
id: TASK-1643
title: 'navbot: nav inference measurement and bot-only nav fixes'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:57:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 737000
card: "navbot"
no_milestone: "follows the navreview card"
branch: agent/navbot
lane: next
verified: U
controls: TODO
owns:
  - "cmd/navinfer/main.go"
  - "cmd/navinfer/collect.go"
  - "cmd/navinfer/analyze.go"
  - "docs/probes/nav-inference-measurement-2026-12-04.md"
  - "internal/bot/failcause.go"
  - "internal/bot/failcause_test.go"
  - "internal/bot/failhazard_test.go"
  - "internal/bot/loop.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/doors_test.go"
  - "internal/d2map/static.go"
  - "internal/d2map/tracker.go"
  - "internal/nav/nav.go"
  - "internal/nav/borderhard_test.go"
  - "internal/d2dworld/testdata/inference"
  - "internal/d2dworld/npcpreset_test.go"
  - "cmd/navinfer/analyze_test.go"
  - "internal/d2dworld/border.go"
  - "internal/nav/exit.go"
  - "internal/nav/breakers.go"
  - "internal/nav/farside_test.go"
  - "internal/nav/seed242_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Measurement over 36 seeds and all Act 1 and 2 levels: inference-error table and total
- [ ] #2 Fix 1: door presets keep built and room, unbuilt doors read closed (test fails first on the seed 207 recording)
- [ ] #3 navbreak: barrels sealing a doorway are operated, typed blocked_by_objects when impossible (test on the seed 242 dump)
- [ ] #4 navfarside: a linked neighbour whose cells across stay closed ends ExitTo with door_far_side after 12 s, not 75 s (test)
- [ ] #5 Fix 2: unwanted border strips are hard cells with a soft fallback (test fails first)
- [ ] #6 Fix 3: Runner.fail follows a typed cause, not the error text (test fails first)
- [ ] #7 Verify: nav sweep before and after on the same seeds, reached and killed
- [ ] #8 Fork-verb recommendation with the numbers
<!-- AC:END -->
