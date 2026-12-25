---
id: TASK-75769
title: 'supplywire: bot sites read the belt trigger through town.SupplyPolicy'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T21:52:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69370000
card: "supplywire"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-24)"
branch: agent/supplywire
lane: next
verified: U
owns:
  - "internal/bot/admission.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/kitrelax.go"
  - "internal/bot/povertyfarm.go"
  - "internal/bot/routeguard.go"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, waits for supplyknob TASK-75766 on main"
result: "not started: card only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24, wiring half of lane-hero's supplyknob (TASK-75766, dark knob town.classSupply, default 0). Blocked until supplyknob is on main (no dependency link: the checker refuses a link to a task not on this branch; the coordinator cuts this card when it lands). Replace each r.e.Tune.Town.BeltTrigger > 0 with bt, _ := town.SupplyPolicy(&r.e.Tune.Town, s.Player.Class) at admission.go:46, kitgate.go:55/75/185, kitrelax.go:27, povertyfarm.go:166, routeguard.go:702 (V origin/main 2026-12-24); the class must be in scope at each site (pass it in where a helper lacks it). Inert while the knob is 0. Two builds in the tests. Details: lane-hero's card 75766.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every listed site reads the belt trigger through town.SupplyPolicy with the hero class; with town.classSupply 0 the behaviour and config_hash are unchanged (effcfg --app before and after)
- [ ] #2 Tests for two classes with the knob on and off at the kit gate and the admission site
- [ ] #3 The card result says what is verified live and what is not
<!-- AC:END -->
