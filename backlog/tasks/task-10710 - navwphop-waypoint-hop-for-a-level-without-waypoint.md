---
id: TASK-10710
title: 'navwphop: waypoint hop when the way back to a level without waypoint has no portal'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T20:10:00Z'
updated_date: '2026-12-07T20:10:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "navwphop"
no_milestone: "follows slice A/B 2026-12-07"
branch: agent/navvoid9905
lane: next
live_check: "An Earned run (Paladin or Sorceress) that dies or chickens in Catacombs 4 (level 37) and returns with no town portal: grep the bot log for 'nav: waypoint hop toward a level without waypoint' with via=Catacombs 2 and then a successful arrival at level 37; success: the line appears at least once and the 'no route' error does not. Runs 6140 and 3007 never logged it (0 hits)."
verified: live
owns:
  - "internal/nav/exit.go"
  - "internal/nav/wphop_test.go"
  - "internal/town/noportal_test.go"
evidence: "go vet + go test -p 1 ./internal/nav ./internal/town ok (worker host, nice 19). Cause read from the A/B bot logs (seed 9740 arm A: Save and Exit chicken, 'back to field: no portal in the unit table', 26 s of on-foot walk 1 -> 27, 'no route from level 27 to 37'). | 2026-12-24 verifybatch1, tip 8c98abb7e5: stored Earned log S2 night-2026-12-24-AD/SXA6114 Sorceress 6114 (run_label Earned, writes_after_start 0, GREEN, pin f72e6fe6d2): 'nav: waypoint hop toward a level without waypoint' from 1 via 35 to 37 at 2026-12-24T14:13:17, then 'arrived in level 35/36/37' at 14:14:52 to 14:14:54; the 'no route from level 1 to 38' lines are a different target (Tristram)"
result: "nav.ToArea takes the waypoint of the route level nearest to a target that has no waypoint (Catacombs 2 for level 37), next nearer on failure (cap 2), then walks the rest; before it walked the whole chain from the town and died on a guessed edge. Offline tests: nav hop sim (hop, untouched waypoint falls back, neighbour is walked) and town BackToField without portal for Paladin and Sorceress. NOT verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after a chicken by Save and Exit the town portal is gone; BackToField had no waypoint for level 37 (none) and walked the chain on foot. Done when: ToArea hops over the nearest route waypoint and the offline tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ToArea hops via the nearest waypoint on the route for a level without waypoint, falls back to the walk
- [x] #2 offline tests for the hop and for BackToField without a portal (Paladin and Sorceress)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): stored Earned log S2 night-2026-12-24-AD/SXA6114 Sorceress 6114 (run_label Earned, writes_after_start 0, GREEN, pin f72e6fe6d2): 'nav: waypoint hop toward a level without waypoint' from 1 via 35 to 37 at 2026-12-24T14:13:17, then 'arrived in level 35/36/37' at 14:14:52 to 14:14:54; the 'no route from level 1 to 38' lines are a different target (Tristram)
