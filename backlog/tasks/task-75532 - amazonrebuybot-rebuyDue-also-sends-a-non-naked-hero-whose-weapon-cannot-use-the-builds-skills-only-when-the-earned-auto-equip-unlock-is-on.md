---
id: TASK-75532
title: >-
  amazonrebuybot: rebuyDue also sends a non-naked hero whose weapon cannot use
  the build's skills, only when the earned auto-equip unlock is on
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T10:14:00Z'
updated_date: '2026-12-23T12:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69291000
card: "amazonrebuybot"
no_milestone: "bot half of amazonrebuy 75525 (agent/amazonrebuy bb7bd8c1a7)"
branch: agent/amazonrebuybot
lane: next
verify: live
verified: U
result: "merged, not verified live: rebuyDue also returns the poverty rebuy plan for a non-naked hero whose worn weapon the town (Town.WeaponUnfit, exported wrapper of weaponUnfit) says cannot use the build main attack, gold >= gearRebuyGold and the rebuy bar, only when resource.BotDecidesGear (gearDecisions=1); player-decides default untouched; naked path unchanged; no new knob"
evidence: "go test -p 1 ./internal/bot ./internal/town; TestWeaponRebuyFollowsGearPolicy, TestWeaponRebuyQuietCases (Amazon, Paladin, Sorceress)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run whose hero wields a melee weapon makes a gear rebuy trip and buys a launcher (auto-equip unlock on)"
started: 2026-12-23
owns:
  - "internal/bot/goal.go"
  - "internal/bot/amazonrebuybot_test.go"
  - "internal/town/rebuy.go"
  - "cmd/d2bot/townforward.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23: the town side (Town.Rebuy/PovertyRebuy count a worn weapon the build main attack cannot use as missing) is done; the bot never asks for the trip for a non-naked hero (goal.go:458 rebuyDue needs v.CanRebuy = naked). The weapon rebuy for a non-naked hero must respect the gear policy. goal.go is the hot file: one branch only, free today. Do not start before amazonrebuy is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rebuyDue (internal/bot/goal.go ~458): when not naked, gold above the rebuy bar and the town says the worn weapon cannot use the build's main attack (exported wrapper around Town weaponUnfit from card amazonrebuy), it returns a poverty rebuy plan; ONLY when the earned auto-equip / gear-decisions unlock is on (knob-less gate on the existing policy; find the policy check the gear verdict uses); default player-decides-gear stays untouched
- [x] #2 tests on two classes: policy off -> no trip, policy on -> trip; naked hero path unchanged; effcfg --app --check reported (expected no move); depends on amazonrebuy bb7bd8c1a7 on main (text link)
- [ ] #3 Live check: an earned Amazon run whose hero wields a melee weapon makes a gear rebuy trip and buys a launcher (auto-equip unlock on) (live check)
<!-- AC:END -->
