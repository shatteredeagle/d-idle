---
id: TASK-75863
title: >-
  ammofirst: ammo is part of the kit for a launcher or thrower hero (knob
  town.ammoFirst, dark)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T02:19:00Z'
updated_date: '2026-12-26T09:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69398000
card: "ammofirst"
no_milestone: "coordinator ask 2026-12-25 after Amazon arm SXA26685"
branch: agent/ammofirst
lane: next
ship: dark
verified: U
owns:
  - "internal/town/ammo.go"
  - "internal/town/ammofirst.go"
  - "internal/town/ammofirst_test.go"
  - "internal/town/chores.go"
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/resource/poverty.go"
  - "internal/resource/types.go"
  - "internal/resource/ammofirst_test.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.ammoFirst.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "town.ammoFirst"
result: 'merged, not verified live; knob town.ammoFirst default 0 (dark). Hero side: town.AmmoFirst(snap, act) returns AmmoNeed{Gold, Empty}; resource.Input.AmmoGold/AmmoEmpty make PovertyCheck count the ammo in the kit, BuyKit buy ammo first (empty quiver and too poor: buys nothing else), PovertyAdvice sell any 1 item when ammo is empty; Chores forces the ammo chore on a potion/scroll visit when ammo is at or under the class reserve (supplypolicy.json ammoFirstQty, Amazon 60). No equipment swap invented (player-owned gear). Wiring needed in the bot lane: internal/bot/leveling.go updateStarvation (and resInput) must set in.AmmoGold/in.AmmoEmpty from town.AmmoFirst(s, act); the fallback attack for ammo 0 with nothing to sell is a bot-lane card (PlayLean in PovertyAdvice names it). Flip plan: Amazon bow arm pair on vs off, then graduate.'
evidence: 'go test -short -count=1 -p 1 ./internal/town ./internal/resource ./internal/env ./internal/combat ./internal/bot ./tools/knobdump on the worker host (green); no-tables run of combat/town/resource green; go vet town/resource/env/bot/d2bot, GOOS=windows vet, leakcheck 0 hits; rig tests TestAmmoFirstNeed, TestAmmoFirstPotionVisit, TestAmmoFirstKit, TestAmmoEmptySellsAnyLoot'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob town.ammoFirst (default 0) and class row ammoFirstQty; knob 0 identical to today
- [x] #2 Poverty kit and BuyKit put ammo first when the hero is a launcher/thrower under the reserve; ammo 0 poverty sells any loot
- [x] #3 Rig tests with Amazon bow, Amazon javelin and Sorceress control
- [x] #4 Gates, preflight, result and wiring notes
<!-- AC:END -->
