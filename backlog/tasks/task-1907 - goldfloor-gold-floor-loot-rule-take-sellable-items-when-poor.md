---
id: TASK-1907
title: >-
  goldfloor: gold floor loot rule: take sellable items when poor (SoloLeveling
  idea)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-24T22:44:00Z'
labels:
  - bot
  - feature
  - lane-hero
  - parked
dependencies: []
priority: medium
ordinal: 766000
card: "goldfloor"
no_milestone: "follows sololeveling research"
branch: agent/goldfloor
lane: parked
verified: U
result: "merged, not verified live. internal/loot/goldfloor.go + goldfloor.json: the poor-mode gold line and the junk sell value rise per difficulty from data (Normal rows absent = the knobs loot.poorGoldBelow / loot.poorMinSell unchanged); Nightmare and Hell numbers are tagged U. Pack pressure: a sell pickup leaves FreeCellsKeep plus sellKeepExtra cells free. Tests live in internal/loot/poor_test.go (outside the card's owns list). Cleanup 2026-12-20: Deferred, not closed: the behaviour change only applies from Nightmare."
evidence: "internal/loot/poor_test.go TestGoldFloorPerDifficulty, TestGoldFloorJudgesByDifficulty (same junk item Drop in Normal, Sell in Nightmare at 600 gold), TestRecoverySellPickupUsesTheLastCells; shipped in 0a6b607f3 (townbuy)"
lane_note: "Nightmare and Hell gold-floor rows cannot fire before an earned run reaches Nightmare (Normal rows are unchanged by design); unfreeze when the first class is green in Normal Act 5 or earlier if epic-slecon re-judges the poor-mode rules (verify matrix class S)"
owns:
  - "internal/loot/goldfloor.go"
  - "internal/loot/goldfloor_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: below a per difficulty gold floor SoloLeveling also picks up sellable items worth at least a price per inventory cell and sells them in town (PickitOverrides.js lines 103-111, TownOverrides.js lines 1040-1052). Our poor early hero puts most gold into potions (XPGAP, knobs town.tpMinGold). Done when: a pure judge rule with the floor as data and a pack pressure guard exists. Ship ON to the canary per the fast lane unless the card review says dark.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 same item judged differently below and above the floor
- [x] #2 pack pressure case keeps room for potions
- [x] #3 floor per difficulty from data
<!-- AC:END -->
