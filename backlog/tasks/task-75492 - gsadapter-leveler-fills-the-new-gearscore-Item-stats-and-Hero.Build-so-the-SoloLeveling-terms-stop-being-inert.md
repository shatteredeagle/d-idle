---
id: TASK-75492
title: >-
  gsadapter: leveler fills the new gearscore Item stats and Hero.Build so the
  SoloLeveling terms stop being inert
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T03:00:00Z'
updated_date: '2026-12-23T04:35:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69271000
card: "gsadapter"
no_milestone: "follows gswtsl 75478 and gsunknown 75479"
branch: agent/gsadapter
lane: next
verify: live
verified: U
result: "merged, not verified live: gearItem fills the SoloLeveling terms from item stats, heroOf passes the active sololeveling_* table id as Hero.Build; tables the weights lack score as the class default"
evidence: "go test -p 1 ./internal/leveler ./internal/gearscore (TestGearAdapter*, TestGearStatIDsMatchTable against the game tables); offline only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned run's gear decision log shows a score that moved by a new term (FCR, IAS, leech, skills)"
started: 2026-12-22
owns:
  - "internal/leveler/gearscore.go"
  - "internal/leveler/gearscore_adapter_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-22. Read ~/code/d2lod-wt/gswtsl/internal/gearscore/SOURCES.md and score.go (branch agent/gswtsl 2c52104055, TASK-75478): gearscore scores the new terms but internal/leveler/gearscore.go (gearItem, heroOf) only fills life, mana, defense, resist, damage, belt, so they are inert. Start the worker ONLY after gswtsl AND gsunknown (TASK-75479, same file) are on main, and sequence with slbuildsdata TASK-75482 (build plumbing: where the hero's sololeveling_* build id comes from): one worker for both, in order. Owner decision 2026-12-22: emulate SoloLeveling for every class, weights and builds. Not verified live until an earned run. Dependencies are text links only (check.py rejects cards not on main yet).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gearItem fills every new gearscore.Item field the item stats carry (FHR, FRW, block, FCR, IAS, regen, min/max/ele damage, attack rating, crushing blow, open wounds, deadly strike, damage to undead/demons, leech, absorb, damage reduction, magic reduction, all/class/tab/key skills, cannot be frozen); the hero builder passes Hero.Build from the hero's plan build id
- [x] #2 tests on two classes: an item with FCR or leech scores differently for a caster and a melee build; a missing build id behaves as the class default and an unknown build errors naming it
- [ ] #3 Live check: an earned run's gear decision log shows a score that moved by a new term (FCR, IAS, leech, skills) (live check)
<!-- AC:END -->
