---
id: TASK-75352
title: 'census3h: census pass P3 hero: one source for each quantity held twice'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T13:55:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75269
priority: medium
ordinal: 69211000
card: "census3h"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/census3h
lane: next
verify: live
verified: U
result: "merged, not verified live. Held-twice list (hero lane, V code read of the three env tuning files, readers and defaults): (1) combat.lowManaWaitMs (internal/env/tuning_combat.go, 700, read internal/combat/resource.go) = resource.lowManaWaitMs (tuning_resource.go, 700, read resource/sim.go, attack.go): same wait, same value; survivor resource.lowManaWaitMs, combat reads Resource. (2) resource.futileStep (tuning_resource.go, 100, read resource/town.go) = town.futileGoldStep (tuning_town.go, 100, read town/chores.go, beltbuy.go, basicsfix.go): same back-off, same value; survivor town.futileGoldStep, resource.FromEnv takes it from Town. Both deleted, keys kept in the retired map; knobs.md 2 rows fewer (combat 82 to 81, resource 82 to 81), config_hash bumped to e8efb7b7f5dd. No default value changes, not config-changing. Not merged, with reason: resource.potionTripMinGold (30) = resource.kitPotionGold (30, price of a Minor Healing Potion) is the same quantity, but its four readers are in internal/bot/goal.go (hot file, one integrator): patch for the bot card 75353 or the goal.go integrator, replace Resource.PotionTripMinGold by Resource.KitPotionGold at goal.go lines 590, 623, 627 and denshuttle_test.go 113-114, then delete the field and add retired_resource_potionTripMinGold.go. Looked at and NOT duplicates (different value or meaning): town.tripRepairPct 20 vs repairBelowPct 30; combat.townPotionMin 2 (belt, at or below) vs town.tripMinHPPotions 2 (belt+pack, below) vs resource.tripHPMin 1; town.healBelowLifePct 70 vs resource.tripHealPct 50. Build-specific: none (values are global knobs; test reads the survivors on two settings)."
evidence: "go build ./...; go vet and go test -p 1 ./internal/env ./internal/combat ./internal/resource ./internal/town; whole-repo run on the worker host: go vet and go test -short; knobdump -write regenerated docs/knobs.md; merge 59c26dd4e1 of agent/census3h on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "commands-only pair (tools/d2ddet/pair.sh --compare) identical before and after on the same seed"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_resource.go"
  - "docs/knobs.md"
  - "internal/combat/resource.go"
  - "internal/resource/tuning.go"
  - "internal/resource/onesource_test.go"
  - "internal/env/retired_combat_lowManaWaitMs.go"
  - "internal/env/retired_resource_futileStep.go"
  - "cmd/d2bot/resource_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 4.1 item 8 pass P3 (duplicates), owner order 2026-12-21 via TASK-75278. A1 answer: only no-reader, never-varies and held-twice knobs are deleted (TASK-75259); nothing is deleted for being cold in Act 1. Done when the hero duplicates are one source each.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 List every hero-lane quantity held by two knobs or constants (the drink thresholds are done by sldrink; find the rest from the linesgold golden and docs/knobs.md) with file and line, in the card result
- [x] #2 Each duplicate is reduced to one source and the other knob is deleted in the same card; the count in docs/knobs.md falls and is printed on the card
- [x] #3 go test of the touched packages passes; a unit test on the Sorceress and one other build reads the surviving source
- [ ] #4 Live check: commands-only pair (tools/d2ddet/pair.sh --compare) identical before and after on the same seed (live check)
<!-- AC:END -->
