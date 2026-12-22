---
id: TASK-25301
title: >-
  knobh2: expose potion-trip gold, poverty sell items, left-behind pack line and
  merc hire gold as knobs (defaults unchanged)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T20:59:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 18211500
card: "knobh2"
branch: agent/knobh2
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/povertysell_test.go"
  - "internal/bot/townconst_test.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_route.go"
  - "internal/task/world.go"
  - "internal/task/act2.go"
  - "internal/task/act3.go"
  - "internal/task/act5.go"
  - "internal/task/hiregold_test.go"
  - "internal/bot/task.go"
  - "internal/bot/plan.go"
  - "internal/bot/gatefloor_test.go"
  - "backlog/tasks/task-24311 - knobwf-expose-worthFloor-and-earlyGap-as-knobs-defaults-unchanged.md"
exclusive: []
contracts: []
result: "H08-H10, H14 are knobs (H08 potionTripMinGold is the gatekn2 knob resource.potionTripMinGold 30, not duplicated here; leftBehindPackPct 80, povertyWalkMinItems 4, povertyPortalMinItems 6; campaign.hireGoldAct2/3/5 1000/1500/20000), defaults unchanged, zero-diff tests; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knobs for H08, H09, H10, H14 with today's defaults, zero-diff tests
<!-- AC:END -->
