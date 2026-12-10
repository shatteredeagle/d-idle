---
id: TASK-1901
title: >-
  packbuffer: a pack buffer of potions separate from the belt (SoloLeveling
  idea)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 760000
card: "packbuffer"
no_milestone: "follows sololeveling research"
branch: agent/packbuffer
ship: on
evidence: "log line `town: pack buffer bought` after a visit; trip reason `pack buffer low`; row route.manakitfit-sorc"
lane: later
verified: U
result: "Pack buffer shipped ON (data in classtraits.json, knobs resource.packBuffer*, shop buys spares after the kit above a gold floor and within free cells, low-water trip before the road guard). Offline tests two classes, fail-first. Mac lab, row route.manakitfit-sorc 8+8 seeds, 2 arms: blocks 37 to 30 and 50 to 41, NOT zero; deaths rose (pooled 24 seeds: off 8, on 15), so the casters carry no buffer since the second check (data); Paladin row no deaths. Verified in the lab, not on a live game. Details docs/probes/pack-buffer-2026-12-05.md"
owns:
  - "internal/d2/classtraits.go"
  - "internal/d2/classtraits.json"
  - "internal/d2/classtraits_test.go"
  - "internal/env/tuning_resource.go"
  - "internal/resource/tuning.go"
  - "internal/resource/types.go"
  - "internal/resource/town.go"
  - "internal/resource/policy_test.go"
  - "internal/town/packbuffer.go"
  - "internal/town/packbuffer_test.go"
  - "internal/town/town.go"
  - "internal/town/chores.go"
  - "internal/bot/packbuffer.go"
  - "internal/bot/packbuffer_test.go"
  - "internal/bot/contracts.go"
  - "internal/bot/loop.go"
  - "internal/bot/resource.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/resource_test.go"
  - "data/seeds/heldout.json"
  - "docs/research/pack-buffer-2026-12-05.md"
  - "docs/probes/pack-buffer-2026-12-05.md"
  - "backlog/tasks/task-1792 - roadmanasupply-why-the-Sorceress-runs-out-of-mana-potions-on-the-Monastery-road.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling carries spare potions in the pack outside the belt (Sorceress 10 mana from clvl 1, Paladin 2 hp and 6 mp from clvl 6; docs/research/sololeveling-deep-read-2026-12-05.md section 4 idea 1). The Sorceress here hits `route guard: blocked monastery (0 mana potions)` because the belt is the only store (TASK-1792). Done when: a per class pack buffer count by clvl is data, the kit planner buys belt first and buffer second, and the trip comes before the road closes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kit planner returns a pack buffer count per class and clvl from data, no class literal in Go
- [x] #2 offline test with two classes (Sorceress 10 mana, Paladin 6): 400 gold buys belt first, buffer second
- [x] #3 the road guard counts belt plus pack (verified: TestFillKitStages, TestTaskWorldCountsPackMana), so a spare keeps the road open; a low-water trip fires before it closes (test)
<!-- AC:END -->
