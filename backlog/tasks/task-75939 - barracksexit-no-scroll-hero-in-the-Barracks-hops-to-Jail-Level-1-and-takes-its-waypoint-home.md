---
id: TASK-75939
title: >-
  barracksexit: no-scroll hero in the Barracks hops to Jail Level 1 and takes
  its waypoint home
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T23:47:00Z'
updated_date: '2026-12-27T00:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69419000
card: "barracksexit"
no_milestone: "door-bench VOID fix from lane-lab logs"
branch: agent/barracksexit
lane: next
verified: U
result: 'merged, not verified live: ToTown from the Barracks with no scroll hops to Jail Level 1 and takes its waypoint (rig test, real tables; table test runs in CI). Not build-specific (area hop table, internal/town/trip.go). Files widened by owner blanket allow: internal/resource/town.go (comment only), internal/town/trip.go, internal/town/barracksexit_test.go, internal/town/barracksexit_table_test.go. proof: fail-before/pass-after'
evidence: 'go test -run FromTheBarracks|HopToNeighbour ./internal/town ok; base fails'
owns:
  - "internal/town/trip.go"
  - "internal/town/barracksexit_table_test.go"
  - "internal/town/barracksexit_test.go"
  - "internal/resource/town.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Door-bench chicken-high-7501 (2026-12-26): Sorceress in Barracks (28) with 0 scrolls; waypointToTown fails (no WP), walkChainToTown hits the far-side door to the Outer Cloister (door_far_side), 'no town portal available' 8 times, then the run ends VOID. Fix: hopToNeighbour 28:29 (internal/town/trip.go, hero-lane file; owns widening by the owner's blanket allow, files named: internal/town/trip.go, internal/town/barracksexit_test.go, internal/town/barracksexit_table_test.go). Default behaviour unchanged elsewhere. Open question for lane-hero: drop 28 from resource.chainHome? Not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ToTown from the Barracks with no scroll reaches town through the Jail Level 1 waypoint; test fails before, passes after
<!-- AC:END -->
