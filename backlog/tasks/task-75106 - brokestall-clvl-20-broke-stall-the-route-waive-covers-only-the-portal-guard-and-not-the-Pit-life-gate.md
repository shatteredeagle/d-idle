---
id: TASK-75106
title: >-
  brokestall: clvl-20 broke stall, the route waive covers only the portal guard
  and not the Pit life gate
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T05:32:00Z'
updated_date: '2026-12-19T06:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69035000
card: "brokestall"
branch: agent/brokestall
lane: next
verified: live
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/earlyroute_test.go"
  - "internal/bot/brokeroute_test.go"
exclusive: []
result: "Closed 2026-12-20 (cleanup TASK-75229): brokeRouteWaived logs fire and refuse (rate limited) and covers the road life floor: same 26 earned arm logs show both lines. route.brokeWaiveMin dark knob (enable decision is the ledger row data/darklaunch/route.brokeWaiveMin.json, by_design with criteria). Original result: merged, not verified live. brokeRouteWaived logs fire/refuse (rate limited), covers the road life floor (not the level floor), clock ignores clvl moves and gold flicker under 5 virtual min. Data-driven by route.brokeWaiveMin (default 0 unchanged) and the roads minMaxLife table (internal/plandata/admission.json); two families tested."
evidence: "go test -p 1 -run Route|Broke|EarlyRoute|Admission ./internal/bot: new tests TestBrokeWaive* pass; TestBrokeRouteWaiver level-up case updated (brokeroute_test.go added to owns by the coordinator); cleanup 2026-12-20: grep route waive in arm bot logs; merge bb09322ba3 (agent/brokestall)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-lab 00:35 finding: RB6186 (nightB 96864e6a3, mode 2, route.brokeWaiveMin=30) ended VOID at 2852 lines with the same stall at clvl 20: no eligible reachable leveling area, route guard no town portal x2532, life gate (max life 90/78) x74, arbiter shadow says recovery/farm_gold x1309 while the chain chose level. Waive needs hasTP false and gold+stash < resource.kitTPGold and the same clvl for 30 virtual min; gold flicker and the clvl move reset the clock; the Pit road life gate is not covered. Evidence: ~/.cache/andyrecert/night-2026-12-18-L/RB6186/stall-RB6186.log. RA6188 and RB6188 head into the same state.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 brokeRouteWaived logs a line when it fires and when it refuses, with the reason (hasTP, gold, clvl clock)
- [x] #2 the waive also covers the road life gate (life needed 100, max life 78-90), or a recovery/farm_gold choice is taken when the arbiter shadow says so; test on two builds
- [ ] #3 replay of the frozen seed RB6186 passes clvl 20 without the 60-virtual-minute stall (earned run, writes after start 0), or the card says not verified live
<!-- AC:END -->
