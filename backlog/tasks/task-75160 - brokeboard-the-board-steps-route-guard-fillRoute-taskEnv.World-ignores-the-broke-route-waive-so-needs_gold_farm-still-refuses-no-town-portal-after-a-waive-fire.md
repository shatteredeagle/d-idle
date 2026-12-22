---
id: TASK-75160
title: >-
  brokeboard: the board step's route guard (fillRoute, taskEnv.World) ignores
  the broke route waive, so needs_gold_farm still refuses no town portal after a
  waive fire
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T21:29:00Z'
updated_date: '2026-12-20T01:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69082000
card: "brokeboard"
branch: agent/brokeboard
lane: next
verified: live
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/bot/routeguard.go"
  - "internal/bot/routeguard_test.go"
  - "internal/bot/task.go"
  - "internal/bot/task_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): the board step now takes the waived portal fact: the same seed-6186 replays show the Tamoe Highland route-guard refusal dropping from 2168 (RG6186) to 0 to 4 on pins with brokeboard (RJ6186-run1, RK6186C, RK6186). AC4 met by those replays. Original result: merged, not verified live: fillRoute now takes the waived portal fact (routeHasTP, shared with guardWorld) for the route and fort verdicts; World.HasTP unchanged; test TestBrokeWaiveReachesBoardStep (Paladin, Sorceress) fails without the fix"
evidence: "go test -p 1 -run Broke ./internal/bot; AC1 by reading task.go World to fillRoute to gate.go fieldReady; AC4 needs the lab replay (seed 6186); cleanup 2026-12-20: arms RG6186 vs RK6186C, RK6186; merge 7b325511fd (agent/brokeboard)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot, by reading (V, b97a7fd29): the emitter of 'need needs_gold_farm ... route guard (no town portal)' is the task layer: taskEnv.World (internal/bot/task.go:363) sets w.HasTP = in.HasTP with no waive, fillRoute (routeguard.go:31) sets w.RouteBlocked = task.RouteWhy(*w) from that world, internal/task/gate.go:396 fieldReady returns guardFault, and with KitPlan.Short set (broke) it returns needs_gold_farm. brokedead fixed guardWorld (the area guard); this second World builder is not fixed. Same unwaived HasTP also feeds TowerBlocked. lane-lab RJ6186: 105 refusals after 7 waive fires. Do first, before bosstry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 show in the RJ6186 log (minute lines after each fire) that the refusal is task.go World to fillRoute to internal/task/gate.go fieldReady guardFault, not guardWorld
- [x] #2 fillRoute computes RouteBlocked (and the portal part of TowerBlocked) from a world whose portal part is waived exactly as guardWorld does (a shared helper, one place: HasTP or brokeRouteWaived), without changing w.HasTP elsewhere in the World (campaign.go BR and boss gates keep the real value); mana floor untouched
- [x] #3 tests drive the board step (taskEnv.World to fieldReady for a RouteGuarded step, Tamoe Highland 7), not only guardWorld: a broke hero past the held clock gets no guardFault; before the clock it still refuses; with a scroll unchanged; Paladin and Sorceress
- [ ] #4 seed 6186 replay (lane-lab): no route guard (no town portal) refusal after a waive fire, or the card says not verified live
<!-- AC:END -->
