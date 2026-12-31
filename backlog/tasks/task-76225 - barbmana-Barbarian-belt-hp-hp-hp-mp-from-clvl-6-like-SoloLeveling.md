---
id: TASK-76225
title: 'barbmana: Barbarian belt hp hp hp mp from clvl 6 like SoloLeveling'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T14:52:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69547000
card: "barbmana"
serves: "player:barbarian-kills-andariel"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/barbmana
lane: next
verify: live
verified: U
evidence: "go vet and go test -p 1 ./internal/resource ./internal/town/belt; local run with manaNeed 1 passes resource and belt, fails only the bot-lane pins listed in docs/barbmana.md"
result: "belt columns already follow manaNeed (colsForNeed, no Go change); tests pin need 1 gives hp hp hp mp and need 0 hp hp hp hp; the data patch Barbarian.manaNeed 0 -> 1 in classtraits.json (bot lane) is in docs/barbmana.md; merged, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Barbarian run whose belt line shows one mana column from clvl 6 and Double Swing casts not stopped by mana"
started: 2026-12-31
owns:
  - "internal/resource/potion.go"
  - "internal/resource/potion_test.go"
  - "internal/resource/policy_test.go"
  - "docs/barbmana.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 22:56'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-31 (lanedec-barbalign TASK-76223): row 5 / C2 of the SL-vs-ours Barb table. Double Swing costs mana; our Barbarian carries no mana potions. Queue after barbdual (TASK-76224, agent/barbdual).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SL cited V: config/Builds/Barbarian.Start.js:108 hp hp hp mp from clvl 6 (C2 in docs/probes/sololeveling-rowbyrow-barbarian-2026-12-21.md)
- [x] #2 Belt column choice gives the Barbarian one mana column from clvl 6, read from data (class traits manaNeed or a per-build belt row), no class check in Go; if the data change is in internal/d2/classtraits.json (bot lane) the report carries the patch
- [x] #3 Tests on two builds: Barbarian gets hp hp hp mp at clvl 6+, a class with manaNeed 0 and no row keeps hp hp hp hp
- [ ] #4 Live check: earned Barbarian run whose belt line shows one mana column from clvl 6 and Double Swing casts not stopped by mana (live check)
<!-- AC:END -->
