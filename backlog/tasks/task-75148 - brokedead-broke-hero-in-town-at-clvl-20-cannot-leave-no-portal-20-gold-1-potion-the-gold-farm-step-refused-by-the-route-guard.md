---
id: TASK-75148
title: 'brokedead: broke hero in town at clvl 20 cannot leave: no portal, 20 gold, 1 potion, the gold-farm step refused by the route guard'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69074000
card: "brokedead"
branch: agent/brokedead
lane: next
verified: U
partial: true
partial_reason: "AC2 fix is one line in internal/bot/routeguard.go, outside owns; patch in the report, test skipped until it lands. AC3 needs the lane-lab replay"
result: "AC1 done: the guard is task.RouteWhy via routeGuardWhy/guardWorld (internal/bot/routeguard.go: w.HasTP = in.HasTP, never asks brokeRouteWaived) for Tamoe Highland (7, RouteGuarded). Fix is one line there (not in owns); test TestBrokeWaiveOpensRouteGuardedGoldFarm is skipped until it lands. Merged, not verified live."
evidence: "RG6186 bot.log: waive fire x51 up to heldMin 1008 with gold 20 while the step stayed 'area not allowed now: Tamoe Highland (7): route guard (no town portal)' x2570; patched locally: go test -p 1 ./internal/bot ok (217 s), test passes on Paladin and Sorceress."
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/earlyroute_test.go"
  - "internal/bot/admission.go"
  - "internal/bot/admission_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-lab RG6186 (13:42, main 134a3c669 with brokestall and brokeadmit): hero reached clvl 20 (43 deaths, 2977 potions used) and ended in town (area 1), gold 20, 1 potion, no town portal; last 51 consecutive minute lines in_town; step 'area not allowed now: Tamoe Highland (7): route guard (no town portal)'; no eligible reachable leveling area for level 20 x276; needs_gold_farm refusals 1691 ('no town portal', '2 healing potions < 4', '30 more gold'); waive fire 51, refuse can pay 27, refuse clock 51. Hypothesis (U): the waive refuses with 'can pay' (gold covers the TP) while the kit gate needs TP plus potions, so neither rule lets the hero out; and the gold-farm step's area guard is not covered by the waive. Evidence: ~/.cache/andyrecert/night-2026-12-18-L/RG6186 (bot.log.zst, stall log). Related: epic-slecon (economy: 2977 potions used).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 from the RG6186 stall log, name which guard refuses the needs_gold_farm step area when the hero has no town portal and little gold, and why the waive refuses it (waive reason can pay versus the kit gate needing a full kit)
- [ ] #2 a broke hero in town with no portal can take a safe gold or low-level farming trip, or the waive and the kit gate agree on what broke means; tests on two builds (Paladin and Sorceress)
- [ ] #3 replay of seed 6186 passes clvl 20 without the 60-virtual-minute town stall (lane-lab, earned run, writes after start 0), or the card says not verified live
<!-- AC:END -->
