---
id: TASK-75103
title: >-
  brokeroute: the route guard 'no town portal' must not deadlock a hero who
  cannot afford a scroll
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T01:22:00Z'
updated_date: '2026-12-19T02:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69032000
card: "brokeroute"
branch: agent/brokeroute
lane: next
verified: live
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/task.go"
  - "internal/bot/brokeroute_test.go"
  - "internal/bot/admission.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_route.go"
  - "docs/knobs.md"
  - "data/darklaunch/route.brokeWaiveMin.json"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): the broke route waive works live: \"route waive fire\" 689 lines and \"route waive refuse\" 2356 in 26 earned arm logs on pins with it (e.g. RG6186 fire 51 / refuse 78, RJ6186-run1 fire 7). route.brokeWaiveMin dark knob (enable decision is the ledger row data/darklaunch/route.brokeWaiveMin.json, by_design with criteria). Original result: merged, not verified live. Option (a) chosen: dark knob route.brokeWaiveMin (default 0 = today), waives the portal part of the road kit when gold plus stash is below kitTPGold and the guard held the hero at one clvl for N virtual min; covers the early guard and admit.MayEnter. GA6188: 811 portal scrolls (73.8k of 151.9k gold, 48 percent), 648 of them after the first refusal; (b) would need gold-farm and shop-plan changes. Needs a paired earned arm to enable."
evidence: "go test -p 1 ./internal/bot -run TestBrokeRouteWaiver (Paladin and Sorceress, default-off case included); log counters from the GA6188 run; cleanup 2026-12-20: grep route waive in arm bot logs RG6186, RJ6186-run1, RK6186C (writes after start 0); merge 3d1de05717 (agent/brokeroute)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of GA6188 (castGuardMode 0, seed 6188, tree nightM, ended VOID at 2202 game min: 'campaign stalled: no progress for 60 virtual min'): NOT a poverty spiral but a ROUTE-GUARD DEADLOCK at clvl 20: step level.21 blocked 656 times 'no eligible reachable leveling area for level 20'; the only candidate, Pit Level 2, refused 1840 times 'route_closed ... Underground Passage Level 1: route guard (no town portal for the underground_passage road)' (internal/bot/earlyroute.go:127; message internal/bot/task.go:1207 noAreaMsg); at the end tp 0, gold 10, stash gold 0, kit need 530 ('town: no withdrawal'): the guard demands a town portal the hero cannot afford, and the portal loop drained the gold earlier: 757 Town Portal scrolls at 90 plus 54 at 100 (~73k gold, 46% of all gold spent) across 41 deaths. Change (design choice, two-build tests): when the route guard refuses for 'no town portal' and the hero cannot afford a scroll (gold < price, stash 0) and has made no progress for N virtual min (profile field, default today's behaviour = no waiver), either (a) waive the guard with a stated reason, or (b) farm gold in an allowed area that needs no portal until a scroll is affordable, with the TP purchase ordered BEFORE potions in the shop plan. Pick one with the numbers; ship dark if (a). Also report: how often the portal loop of the death spiral buys scrolls (90 gold per trip). Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 no deadlock when a scroll is unaffordable, two-build test, option chosen with numbers
<!-- AC:END -->
