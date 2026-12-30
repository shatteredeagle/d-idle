---
id: TASK-76175
title: 'bossstagekit: no Andariel pull without a town-portal scroll and healing potions: hold in town (floor as data in the encounter row)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T02:22:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69523000
card: "bossstagekit"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/bossstagekit
lane: next
verify: live
verified: offline
result: "Verified live for the kit retreat (shown, not a statistic; Earned, writes after start 0, pin 6ee56c483d): 3606 (12.0 vmin) one kit retreat at 1 potion then killed Andariel; 3607 four Andariel runs, run 4 used all 3 kit trips and killed her (505.7 vmin); baseline 3600 RED. kitMinPotions (new encounter row field) sends the hero back through the open staging portal to restock when fewer healing potions than the floor are held, also on rows with noPercentRetreat; floors in internal/boss/encounters.json: Andariel sorceress, necromancer, amazon 2; paladin, barbarian, unscoped 1; door gate (refuseMinPotions 1, pullMinTP 1) unchanged; merged, not verified live: Done only after an earned E2 Sorceress rerun with zero writes after start"
live_check: "lane-lab earned E2 Sorceress rerun (e2retap merged), zero writes after start: either a kill or a hold-in-town line instead of entering with 0 potions"
started: 2026-12-29
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encounter.go"
  - "internal/boss/run.go"
  - "internal/bot/stagehold.go"
  - "internal/boss/kitfloor_test.go"
  - "internal/boss/andretreat_test.go"
  - "internal/boss/yield_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 -p 1 ./internal/boss ./internal/bot on the lab: ok; TestKitFloorRetreat (Paladin, Sorceress), TestKitFloorNeedsATrip, TestKitFloorUnknownEncounter, TestKitFloorValidation; lab E2 Sorceress runs 3606 L4064 and 3607 L112915, L209426 in ~/.cache/e2-out/c-arena.andariel.sorceress.from-earned-save-{3606,3607}"
updated_date: '2026-12-30 02:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 entered the Andariel fight with 0 healing potions and no portal scroll (log 46386-46667), so the portal escape could not open and she ended in a chicken Save and Exit. Fix: do not start or continue the pull below a kit floor; hold in town and restock. Decision: coordinator accepted 2026-12-29 (TASK-76172 step 2). A play change: Done only after an earned E2 Sorceress run with zero writes. Do NOT touch the chicken.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Boss encounter row carries the kit floor (town-portal scroll count, healing potions) as data; the stage hold and the boss run read it; no class or skill literal in Go
- [x] #2 Tests with Paladin and Sorceress rows; ships on by default; card result names the build-specific part and where its data lives
- [x] #3 Live check: lane-lab earned E2 Sorceress rerun (e2retap merged), zero writes after start: either a kill or a hold-in-town line instead of entering with 0 potions (live check)
<!-- AC:END -->
