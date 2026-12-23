---
id: TASK-75518
title: >-
  andyhold: a closed road makes the Andariel start a hold, not three strikes
  that park the chunk
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T07:10:00Z'
updated_date: '2026-12-23T08:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69285000
card: "andyhold"
no_milestone: "from docs/probes/sorcdoor1-cause-2026-12-23.md ranked fix 2 (agent/sorcdoor1study 190c1e1381)"
branch: agent/andyhold
lane: next
verify: live
verified: U
result: "merged, not verified live: a closed-road refusal from the walk hop guard (errAreaGated, code route_closed) is tagged task.Hold in the bot tag(); the executor takes no strike and the board holds instead of parking; board readiness adds a route_closed reason (risky) while the walk to the boss area is refused at a hop. effcfg hash f107771bd2a4 unchanged."
evidence: "go test -p 1 internal/task internal/questboard; go test internal/bot TestClosedRoadRefusalHoldsNotParks TestBoardReadinessNamesAClosedRoad TestActGate*; go run ./cmd/effcfg --app --check (f107771bd2a4)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Sorceress Andariel arm: a Start tap while the Underground Passage road is closed leaves the chunk held (not parked) and does not burn a Stop"
started: 2026-12-23
owns:
  - "internal/task/executor.go"
  - "internal/task/andyhold_test.go"
  - "internal/questboard/questboard.go"
  - "internal/task/kind.go"
  - "internal/bot/task.go"
  - "internal/bot/actgate.go"
  - "internal/bot/andyhold_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause V in the study: the first step 'Go to Catacombs level 4' is refused by the walk-time hop guard (internal/bot/routeguard.go, earlyRouteCheck earlyroute.go:105-108); the executor counts a danger run fault as a strike (internal/task/executor.go:665) and parks the group after MaxDeaths strikes (executor.go:254-270, MaxDeaths 3 at :71), so each Andariel tap was parked within seconds and 40 taps were burned; questboard.go:1034-1040 hold branch loses to the executor park (study open point, U why). Do NOT change the road life floor or the Sorceress table (owner call, decision note on card sorcdoor1study 75513). The tapper cap is a lab card (fix 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a to-catacombs refusal whose cause is route_closed (route guard, area not allowed now) is a hold: executor.go:664-667 does not count it as a strike 'too weak for' / does not park the group after MaxDeaths; gate.go:402 and boardrefusal.go already call it a hold: make the executor agree; other danger faults keep today's strikes
- [x] #2 board readiness for a chunk also includes the destination walk's first hop guard (not only the destination early road), so the chunk does not read 'ready, risky' while the first step is bound to fail; tests on two classes (Sorceress and Paladin refusal text from stallroot_test.go); effcfg --app --check reported (code only: expected no move)
- [ ] #3 Live check: an earned Sorceress Andariel arm: a Start tap while the Underground Passage road is closed leaves the chunk held (not parked) and does not burn a Stop (live check)
<!-- AC:END -->
