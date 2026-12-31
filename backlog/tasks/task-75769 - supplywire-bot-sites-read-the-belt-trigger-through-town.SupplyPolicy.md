---
id: TASK-75769
title: 'supplywire: bot sites read the belt trigger through town.SupplyPolicy'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T21:52:00Z'
updated_date: '2026-12-25T01:43:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69370000
card: "supplywire"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-24)"
branch: agent/supplywire2
lane: next
verified: U
owns:
  - "internal/bot/admission.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/kitrelax.go"
  - "internal/bot/povertyfarm.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/kitrelax_test.go"
  - "internal/bot/kitrelaxdefault_test.go"
  - "internal/bot/supplywire_test.go"
exclusive: []
contracts: []
result: "built and unit-tested, not verified live: all 7 BeltTrigger sites (admission.go:46, kitgate.go three, kitrelax.go, povertyfarm.go, routeguard.go) read Runner.beltTrigger(s) = town.SupplyPolicy(class); relaxKit gained the snapshot argument. Inert while town.classSupply is 0: no tuning or data touched, effcfg --app hash e1ed46562f83. With 1 the Barbarian, Amazon and Necromancer rows turn the trigger off, Paladin and Sorceress keep the global knob. Class data lives in internal/town/supplypolicy.json"
evidence: "go test -p 1 ./internal/bot -run BeltTrigger|Relax|Kit|Admi|Poverty|RouteGuard (TestBeltTriggerReadsClassSupply, TestRelaxKitFollowsClassSupply)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24, wiring half of lane-hero's supplyknob (TASK-75766, dark knob town.classSupply, default 0). Blocked until supplyknob is on main (no dependency link: the checker refuses a link to a task not on this branch; the coordinator cuts this card when it lands). Replace each r.e.Tune.Town.BeltTrigger > 0 with bt, _ := town.SupplyPolicy(&r.e.Tune.Town, s.Player.Class) at admission.go:46, kitgate.go:55/75/185, kitrelax.go:27, povertyfarm.go:166, routeguard.go:702 (V origin/main 2026-12-24); the class must be in scope at each site (pass it in where a helper lacks it). Inert while the knob is 0. Two builds in the tests. Details: lane-hero's card 75766.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every listed site reads the belt trigger through town.SupplyPolicy with the hero class; with town.classSupply 0 the behaviour and config_hash are unchanged (effcfg --app before and after)
- [x] #2 Tests for two classes with the knob on and off at the kit gate and the admission site
- [x] #3 The card result says what is verified live and what is not
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED: same as 75766, the wiring is inert at knob 0 and no stored arm has town.classSupply 1. Needed: the supplyarm Earned arm on a pin containing 9c4d9241eb.
