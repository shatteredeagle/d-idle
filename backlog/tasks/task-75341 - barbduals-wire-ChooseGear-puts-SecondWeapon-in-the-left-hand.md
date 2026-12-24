---
id: TASK-75341
title: 'barbduals-wire: ChooseGear puts SecondWeapon in the left hand'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T03:05:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75305
priority: low
ordinal: 69206000
card: "barbduals-wire"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/barbduals-wire
lane: next
verify: live
verified: U
result: "merged, not verified live: ChooseGearFor(build, clvl, eq, pack) puts gear.SecondWeapon in the left hand; Leveler.SwapsFor (Equip) uses it. Data: build main_attack rows + skills.txt itypeb. Note: Double Swing starts at clvl 18 in barbarian_melee_normal30 (Bash before), so tests use clvl 18, not 6. PlanBuys and the shop pack-trim still use plain ChooseGear (no build)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: fresh Barbarian wears two one-hand weapons from clvl 18 and casts Double Swing, log line of the off-hand swap"
evidence: "merge 340f02036b of agent/barbduals-wire on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
owns:
  - "internal/leveler/score.go"
  - "internal/leveler/equip.go"
  - "internal/leveler/dualwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-75305 (barbduals, branch agent/barbduals, merging to main shortly): that card adds gear.NeedsPair and gear.SecondWeapon(build, clvl, equipped, pack) in internal/gear/gear.go, which names the one-hand weapon the off-hand should hold so the build's main attack (Double Swing) is castable. Nothing calls it yet. Wire it into leveler.ChooseGear (internal/leveler/score.go:372): when SecondWeapon returns a non-empty base code, the left-hand slot takes that pack item and the shield or empty hand is replaced; Stackable items are ineligible. Do not start before TASK-75305 is on main. Done when the test names are green and the live box reads a log line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go test -count=1 -p 1 ./internal/leveler -run TestChooseGearSecondWeapon passes: for barbarian_melee_normal30 at clvl 6 with an axe worn and a second one-hand axe in the pack, ChooseGear returns a Swap that puts gear.SecondWeapon's item in the left hand (BodyLHand), and the same call for one other build (default Sorceress, NeedsPair false) returns no left-hand swap from this rule
- [x] #2 A Stackable item (thrown or ammo stack) is never offered as the second weapon; a test pins it
- [x] #3 go vet ./internal/leveler clean; no class or skill literal in Go, the build name and pack come in as data (AGENTS.md Build flexibility)
- [ ] #4 Live check: lane-lab: fresh Barbarian wears two one-hand weapons from clvl 18 and casts Double Swing, log line of the off-hand swap (live check)
<!-- AC:END -->
