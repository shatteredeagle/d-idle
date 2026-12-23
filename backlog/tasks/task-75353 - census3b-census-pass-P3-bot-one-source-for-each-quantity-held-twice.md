---
id: TASK-75353
title: 'census3b: census pass P3 bot: one source for each quantity held twice'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T13:56:00Z'
updated_date: '2026-12-23T08:30:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-75352
priority: medium
ordinal: 69212000
card: "census3b"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/census3b
lane: next
verify: live
verified: U
result: "merged, not verified live. Duplicate found and fixed: resource.potionTripMinGold (30, internal/bot/goal.go 590/623/627 gate, denshuttle_test.go 113) = resource.kitPotionGold (30, same price); the knob, its field in env.ResourceTuning and resource.Tuning, FromEnv copy and registration are deleted (retired_resource_potionTripMinGold.go), goal.go reads KitPotionGold; resource knobs 81 -> 80, config_hash ad7fa5271125 -> f107771bd2a4. Found, left: (1) internal/bot/geargate.go:19 const gearRebuyGold 150 vs bot.gearMinGold 150 (shop gate, range 150..1500): similar not identical, a naked rebuy trigger vs a shopping gate, coupling them would change play when the knob is tuned; (2) resource.reserveGold 30 / poorGold 150 vs kitPotionGold 30 / gearMinGold 150: different meaning (a spend floor and a life-before-mana line), same defaults by coincidence; (3) bot.repeatSiteBanMin 30 / repeatSiteWindowMin 30 and bot.stallWarnMin 30 / stallExitMin 30: two stages of one ladder, not one quantity; (4) boss.brCasterLevel / brMeleeLevel 6/6, route.barracksMinLevel / barracksMinLevelCaster 11/11, route.monasteryMinLevel / monasteryMinLevelMerc 10/10: per-class or per-merc overrides by design; (5) route.barracksMinLevel 11 vs quests.andarielGateLevel 11 (an act-gate override, different gate); (6) bot.resupplyPotions 2 vs campaign.denPotionEntry 2 / denWaiverPotions 2 (field trip floor vs Den entry floors, separate rules). Bot knobs checked: all 229 rows of bot, campaign, route, nav, boss, quests, ladder, leveler in docs/knobs.md grouped by equal default and unit, then read by meaning."
evidence: "go run ./cmd/effcfg --app --check (config f107771bd2a4); go run ./tools/knobdump -write; go vet and go test -p 1 for internal/env, internal/resource, cmd/d2bot, internal/bot; internal/resource/onesource_test.go TestPotionGoldSingleSource (two price settings, knob gone); internal/bot/denshuttle_test.go TestFullKitAndPotionPriceKnobs (Sorceress and Paladin)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "commands-only pair identical before and after on the same seed"
owns:
  - "internal/env/tuning.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_nav.go"
  - "docs/knobs.md"
  - "internal/bot/goal.go"
  - "internal/bot/denshuttle_test.go"
  - "internal/bot/andplan_test.go"
  - "internal/env/retired_resource_potionTripMinGold.go"
  - "internal/env/tuning_resource.go"
  - "internal/resource/tuning.go"
  - "internal/resource/onesource_test.go"
  - "cmd/d2bot/resource_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 4.1 item 8 pass P3, bot half, after the hero half (ADR 0045 seam rule: hero first). Same A1 limit as census3h.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 List every bot-lane quantity held by two knobs or constants with file and line in the card result
- [x] #2 Each duplicate is reduced to one source and the other knob deleted in the same card; the knob count printed on the card falls
- [x] #3 go test of the touched packages passes; test on two builds reads the surviving source
- [ ] #4 Live check: commands-only pair identical before and after on the same seed (live check)
<!-- AC:END -->
