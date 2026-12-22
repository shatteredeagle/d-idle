---
id: TASK-6040
title: 'monkgatenav: Monastery Gate door unreachable from the south nook'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T10:00:00Z'
updated_date: '2026-12-07T10:00:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 6040000
card: "monkgatenav"
no_milestone: "bug found in live earned runs (Paladin 2601, Sorceress 2711/2713)"
partial: true
partial_reason: "live verification run pending (job id in the report)"
branch: agent/monkgatenav
lane: next
ship: on
verified: live
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/monkgate_test.go"
evidence: "go vet + go test -p 1 ./internal/nav ./internal/bot (worker host, nice 19); TestExitToOpensTheMonasteryGateDoorFromTheNook fails without the fix with the live error and position (no exit to that level: level 27 from 26, at {152 85}) Cleanup 2026-12-20: in 11 Earned bot logs (run_label Earned, writes after start 0) of the andyrecert nights 2026-12-15 to 2026-12-17, bot commits 91bba9d58 to a3f2e9006 the Outer Cloister is entered 120 times against 132 Monastery Gate entries, and `nav: gate door walk interrupted` (the fight-cut walk) appears 599 times against 57 real `could not reach the gate door` lines."
result: "Cause (V from the logs, sim-reproduced on the logged grid): useDoorAt walked to the door cell (140,78), which is blocked; the planner snapped the goal to (140,76), BEHIND the door (tie with (140,80) on the near side), so the plan was partial, and the hard border cells toward the Tamoe Highland cut the only way from the south nook (rows 88-89 under the pillar at x 151); the closest reachable point was in the nook ({154 85}), the door was never used and ExitTo failed with 'no exit to that level: level 27 from 26' (24x Sorceress seed 2711, 128x Paladin seed 2601). Fix: useDoorAt walks to the reachable cell on the character's side nearest the door (nearestReachableTo, within 8) with a complete plan, which the soft-border retry of planSearch then finds. Class-agnostic, no build data. Not verified live yet (verification run: see report)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: earned runs of every class could not cross from the Monastery Gate's south nook (beside the Tamoe Highland) to the Outer Cloister: "nav: could not reach the gate door ... reached the closest reachable point {154 85} to {140 78}", then "no exit to that level: level 27 from 26" (Paladin job 20261206-200220-173a4b-f1fcec, 11 deaths in the nook; Sorceress seeds 2711 and 2713 parked on the Andariel quest). Done when: the walk to a door ends on its near side and the nav test on the logged grid crosses for two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause named with the trace lines that prove it
- [x] #2 useDoorAt walks to the reachable cell nearest the door, not the blocked door cell
- [x] #3 Regression test on the logged Monastery Gate grid, Paladin and Sorceress, fails without the fix
- [ ] #4 Fresh earned run crosses the Monastery Gate door from the nook (live verification)
<!-- AC:END -->
