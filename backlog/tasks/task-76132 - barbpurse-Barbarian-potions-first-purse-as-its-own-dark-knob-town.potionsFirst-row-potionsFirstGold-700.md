---
id: TASK-76132
title: 'barbpurse: Barbarian potions-first purse as its own dark knob (town.potionsFirst), row potionsFirstGold 700'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T05:13:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-15
dependencies: []
priority: medium
ordinal: 69507000
card: "barbpurse"
serves: "player:Barbarian stops starving on potions at Andariel"
branch: agent/barbpurse
lane: next
ship: dark
verified: U
owns:
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/town/shop.go"
  - "internal/town/supplypolicy_test.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.potionsFirst.json"
  - "docs/probes/barbpurse-2026-12-29.md"
  - "release/gates.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "town.potionsFirst"
result: "merged, not verified live: knob town.potionsFirst dark, Barbarian potionsFirstGold 700, config_hash repinned; lab A/B per docs/probes/barbpurse-2026-12-29.md"
evidence: "go test -p 1 ./internal/town ./internal/env (TestPotionsFirstKnobAlone, TestPotionsFirstGoldRows); tools/ci/cfgpin_check.sh ok"
updated_date: '2026-12-29 17:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Barbarian G1 arms spend 36 percent of gold on portal scrolls and end visits with 0 potions; the potions-first purse rule was reachable only through town.classSupply. Judgement (J): scroll spend drops 25-40 percent, not measured. UNVERIFIED: the shop stocks only Minor Healing at 30 gold. OPEN ITEM: merc revive cost (26 percent of gold, arm 129361) is unexamined. Done when the knob ships dark and the lab arm is queued.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.potionsFirst (default 0, [dark-launch], darklaunch row owned by hero-lane) reads PotionsFirstGold; town.classSupply no longer required; 0 = today
- [x] #2 Barbarian row potionsFirstGold 700; Sorceress (no field) unchanged; tested on both
- [x] #3 go vet and go test -p 1 ./internal/town ./internal/env pass; config_hash repinned alone; preflight clean
- [x] #4 result says merged, not verified live; lab A/B spec in docs/probes/barbpurse-2026-12-29.md
<!-- AC:END -->
