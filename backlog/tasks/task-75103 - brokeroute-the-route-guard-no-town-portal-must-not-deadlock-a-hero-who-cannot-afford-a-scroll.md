---
id: TASK-75103
title: 'brokeroute: the route guard ''no town portal'' must not deadlock a hero who cannot afford a scroll'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T01:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69032000
card: "brokeroute"
branch: agent/brokeroute
lane: next
verified: U
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/task.go"
  - "internal/bot/brokeroute_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of GA6188 (castGuardMode 0, seed 6188, tree nightM, ended VOID at 2202 game min: 'campaign stalled: no progress for 60 virtual min'): NOT a poverty spiral but a ROUTE-GUARD DEADLOCK at clvl 20: step level.21 blocked 656 times 'no eligible reachable leveling area for level 20'; the only candidate, Pit Level 2, refused 1840 times 'route_closed ... Underground Passage Level 1: route guard (no town portal for the underground_passage road)' (internal/bot/earlyroute.go:127; message internal/bot/task.go:1207 noAreaMsg); at the end tp 0, gold 10, stash gold 0, kit need 530 ('town: no withdrawal'): the guard demands a town portal the hero cannot afford, and the portal loop drained the gold earlier: 757 Town Portal scrolls at 90 plus 54 at 100 (~73k gold, 46% of all gold spent) across 41 deaths. Change (design choice, two-build tests): when the route guard refuses for 'no town portal' and the hero cannot afford a scroll (gold < price, stash 0) and has made no progress for N virtual min (profile field, default today's behaviour = no waiver), either (a) waive the guard with a stated reason, or (b) farm gold in an allowed area that needs no portal until a scroll is affordable, with the TP purchase ordered BEFORE potions in the shop plan. Pick one with the numbers; ship dark if (a). Also report: how often the portal loop of the death spiral buys scrolls (90 gold per trip). Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 no deadlock when a scroll is unaffordable, two-build test, option chosen with numbers
<!-- AC:END -->
