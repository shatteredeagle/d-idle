---
id: TASK-8310
title: 'sorcstandoff: staged boss fights yield on the row retreat line; Sorceress crowd line; potion check at the lair door'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T17:10:00Z'
updated_date: '2026-12-07T17:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 734000
card: "sorcstandoff"
no_milestone: "earned Sorceress at Andariel diagnosis"
branch: agent/sorcstandoff
verified: live
ship: on
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/run.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encounter_test.go"
  - "internal/boss/restock_test.go"
  - "internal/boss/yield_test.go"
  - "internal/combat/stagedyield.go"
  - "internal/combat/stagedyield_test.go"
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "cmd/d2bot/boss.go"
  - "docs/probes/sorc-standoff-2026-12-07.md"
evidence: "job 20261207-075816-3229d3-208cb0 seed 2710: the three Andariel slices ran 11.4, 9.1 and 10.0 s of game time for a 1 s wall slice; life 70 to 42 (line 40, no retreat) then dead, 83 to 16, 100 to 51 then dead; 8 to 27 adds; Sorceress row had no crowd line; attempt 2 entered with 3 healing potions | Earned Sorceress run level.fresh-andariel-sorc-b seed 3007 (pin 2e7fd71c3, ledger run_label Earned, writes after start 0, Andariel killed; docs/probes/earned-andariel-sorc3007-2026-12-18.md): \"combat staged: retreat line crossed, back to the boss runner\" 2 times (life 38 and 42, 33 hostiles), kill on the next boss-run attempt; Earned Paladin run level.fresh-andariel-b-recert seed 6140 (pin 6c033f5d1, run_label Earned, writes after start 0, GREEN; docs/probes/earned-andariel-f6140-2026-12-18.md): 1 time at life 44%."
result: "Diagnosis in docs/probes/sorc-standoff-2026-12-07.md: the boss runner reads the retreat line only between wall-clock slices (about 10 game s each in the lockstep lab) and the Sorceress row had no crowd line, so the earned hero died inside a slice. Fix: the fighter ends a staged slice when the row's retreat line (crowd line included, trips left) is crossed and the runner takes the portal trip at once (boss.RetreatYielder, combat.ErrStagedYield; switch: boss.behaviour); Sorceress row gets crowdN 5 / crowdRadius 12 / crowdRetreatPct 65; new row field pullMinPotions 6 makes the arrival restock visit also go for healing potions. Class-agnostic; only the Sorceress crowd numbers are build data (encounters.json). Tests on Sorceress and Paladin; boss, combat, cmd/d2bot, internal/bot green. NOT verified live or in the arena. | Cleanup 2026-12-20 (bclean-verify4): verified live on both classes: the staged-yield line fires and the run goes on to a kill. AC4 arena A/B was never run and is superseded by earned rows (owner order of work 2026-12-14)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned Sorceress (seed 2710) died to the Dark Ones at Andariel in all three tries with the retreat never firing: the runner's retreat line is read between 1 s wall slices that run about 10 s of game time in the lockstep lab, and her row had no crowd line; one try entered the lair with 3 healing potions while the gate wants 6. Done when: a staged fight hands the decision back to the runner as soon as its line is crossed, the Sorceress row retreats early in a crowd, the door checks the potion count, tested on two classes, and the A/B is run or owed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fighter ends a staged Kill or Clear slice on the runner's retreat line and the runner takes the trip at once (Sorceress and Paladin tests, lockstep slice test)
- [x] #2 Sorceress encounter row carries the crowd retreat line
- [x] #3 Restock visit at the arrival also goes when healing potions are under pullMinPotions (two classes tested)
- [ ] #4 Arena A/B (A/A first, 8 registered seeds, kit below T18) and a live earned re-run show the effect
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
