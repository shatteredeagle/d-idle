---
id: TASK-75521
title: 'amazonlauncher: the leveler slots a bow or crossbow for a class whose build asks for a launcher'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T07:39:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69286000
card: "amazonlauncher"
no_milestone: "from docs/probes/amazoncast-cause-2026-12-23.md ranked fix 1 (agent/amazoncastbug 80cecfcdb0)"
branch: agent/amazonlauncher
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon rerun logs Magic Arrow or Exploding Arrow hits and the equipment lines show a bow or crossbow in the main hand"
started: 2026-12-23
owns:
  - "internal/leveler/score.go"
  - "internal/leveler/amazonlauncher_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause V in the study: the Amazon never wielded a bow so gearFilter (internal/combat/gearcheck.go:80) dropped every bow skill and she cast plain Attack (155400 hits in run R). Both runs swapped the starting Javelin for melee weapons because slotsFor gives launchers no slot. Bot-lane half only (internal/leveler is bot). Owner decision: SoloLeveling emulation for every class; the Amazon default is now sololeveling_amazon_start.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 slotsFor (internal/leveler/score.go:115-117) gives a launcher a slot for a class/build whose data asks for one (data: the build's main_attack skills or the class profile, no class check in Go); other classes unchanged; test on two classes (Amazon and Sorceress or Paladin)
- [ ] #2 effcfg --app --check reported; the hero-lane halves (gear.go buildNames, loot g-poor-gear row, town rebuy trigger) are listed in the card result as text for the hero brief, not edited here
- [ ] #3 Live check: an earned Amazon rerun logs Magic Arrow or Exploding Arrow hits and the equipment lines show a bow or crossbow in the main hand (live check)
<!-- AC:END -->
