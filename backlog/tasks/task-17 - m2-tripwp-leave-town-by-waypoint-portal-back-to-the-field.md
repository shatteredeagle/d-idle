---
id: TASK-17
title: "m2-tripwp: leave town by waypoint, portal back to the field"
status: Done
assignee:
  - credit-runner
created_date: '2026-11-04T00:00:00Z'
updated_date: '2026-11-04T00:00:00Z'
labels:
  - bot
  - feature
  - parked
  - soak
  - lane-bot
milestone: m-15
dependencies: []
priority: low
ordinal: 17000
card: "m2-tripwp"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/town/trip.go"
  - "internal/town/trip_test.go"
  - "internal/bot/waypoints_test.go"
  - "docs/tripwp.md"
  - "docs/probes/tripwp/**"
exclusive:
  - "soak-slot:3"
branch: "agent/m2-tripwp"
agent: "m2-tripwp"
result: "obsolete: on main: travelTo takes the waypoint trip out of town (wpHub, act2fixes 08c923a9dd and 55d5786d16) and town.BackToField returns by portal (internal/town/trip.go, portalsupply2 d42e559f56); this card's branch never ran. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark)."
live: ""
merge_hash: ""
overlap: ""
source: "openspec-final:openspec/changes/m2-tripwp"
contracts: ["proposed/m2-tripwp"]
evidence: "commits 08c923a9dd, 55d5786d16, d42e559f56"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

xpgap measured (24 virtual hours, 85 town trips): a trip costs about 4 minutes of which 2.4 are the walk back to the field, 14 percent of all time is `Returning to the field` at 11 kills/h, and chicken leave-game restarts are 21 percent of the long kill gaps at 129 s each (docs/d2d-xp-gap.md). The bot walks out of the Rogue Encampment even when the target area's waypoint is active and leaves the game on a chicken when a portal would do. Both are nav and trip policy, not economy.

What changes:
- internal/town/trip.go, internal/bot/waypoints.go: leave town by the waypoint when the target area's waypoint (or the nearest activated one on the way) is active; walk only when none is; return through the open portal when one exists.
- Chicken: portal to town when a scroll or tome charge is held, leave-game only without one (the restart path stays for the no-portal case).
- A paired before/after per docs/ab-design.md (8 seeds per arm, 2 virtual hours): `Returning to the field` share and restarts per hour.
- Delta: early-game-policy ADDED `Leave town by waypoint`.

Parked: same as m2-roam

Gates (from the card):
- paired before/after per docs/ab-design.md: `Returning to the field` at most 7 percent of time (was 14) and bot restarts per virtual hour at most half of before, interval excluding zero, raw in docs/probes/tripwp
- go test -p 1 ./internal/town ./internal/bot -run 'Trip|Waypoint|Chicken' passes including TestLeaveTownByActiveWaypoint and TestChickenPortalsWhenScrollHeld
- go run ./cmd/leakcheck -mode fail finds 0; tools/agentreap.sh m2-tripwp leaves nothing

Source: git tag openspec-final, openspec/changes/m2-tripwp/ (this task is the copy).

Done when: Read docs/d2d-xp-gap.md (trip costs), internal/town/trip.go, internal/bot/waypoints.go (the 10 minute...; Waypoint out of town and portal return; chicken by portal when a scroll is held; Paired before/after; docs/tripwp.md; changecheck, leakcheck, validate; reap (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 1.1 Read docs/d2d-xp-gap.md (trip costs), internal/town/trip.go, internal/bot/waypoints.go (the 10 minute failed-trip latch), docs/basics-audit.md E3; failing tests first (obsolete: on main: travelTo takes the waypoint trip out of town (wpHub, act2fixes 08c923a9dd and 55d5786d16) and town.BackToField returns by portal (internal/town/trip.go, portalsupply2 d42e559f56); this card's branch never ran)
- [x] #2 1.2 Waypoint out of town and portal return; chicken by portal when a scroll is held (obsolete: on main: travelTo takes the waypoint trip out of town (wpHub, act2fixes 08c923a9dd and 55d5786d16) and town.BackToField returns by portal (internal/town/trip.go, portalsupply2 d42e559f56); this card's branch never ran)
- [x] #3 1.3 Paired before/after; docs/tripwp.md; changecheck, leakcheck, validate; reap (obsolete: on main: travelTo takes the waypoint trip out of town (wpHub, act2fixes 08c923a9dd and 55d5786d16) and town.BackToField returns by portal (internal/town/trip.go, portalsupply2 d42e559f56); this card's branch never ran)
<!-- AC:END -->
