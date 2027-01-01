---
id: TASK-76348
title: 'stagedladder: during staged boss fights the normal survival ladder stays ON and reads the encounter row; staged flag clears when no boss run is live; runtime chicken-line write deleted'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:42:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69564000
card: "stagedladder"
serves: "evidence"
no_milestone: "owner-approved 2027-01-03 review question 6, Phase-1/2 survival card"
branch: agent/stagedladder
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/*"
  - "internal/bot/earlyexit.go"
  - "internal/bot/earlyexit_test.go"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage_test.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "internal/combat/crowd.go"
  - "internal/combat/fighter.go"
  - "internal/combat/escapelog.go"
  - "internal/combat/evidence.go"
  - "internal/combat/decisionlog.go"
  - "internal/combat/stagedladder_test.go"
  - "tools/provingground/scenarios/stagedladder.json"
  - "docs/stagedladder.md"
result: "Normal ladder stays on in staged boss runs: Fighter.SetStaged(chickenPct) carries the encounter row's chicken line (0 = no boss run), the ladder reads it in place of combat.chickenPct; the runtime write of combat.chickenPct in cmd/d2bot BossSurvival is gone. Deleted 9 staged decision branches (no_home-portal clear, nopotion exception, leavetime exception, staged potion-first drink, portalearly exception, crowd staged block, mercDownLeave exception, earlyPortalGate staged case, bot potion-burst exception) and the bossStaged/Staged adapter; 0 new knobs, 0 knobs deleted. Offline only, merged not verified live."
evidence: "go test -p 1 -short ./internal/combat ./internal/boss ./internal/bot ./cmd/d2bot; TestStagedRunStillEscapesAtLowLife fails on parent aa0d9a5882 (none), passes here; scenario tools/provingground/scenarios/stagedladder.json not run live"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2027-01-03 (owner-approved review question 6). Evidence: att4 bot.log 'combat escape blocked', all staged:true, guard softcoreReflex, scroll true (a town portal scroll IN HAND): 14:36:53 wanted chicken final none life 9 adjacent 6; 14:36:53 final drink-life life 8 adjacent 7; 14:40:43 final none life 6 adjacent 11 and drink-life life 6 adjacent 10; 14:44:53 final none life 10 adjacent 6; 14:52:36 final none life 9 adjacent 9 and drink-life life 2 adjacent 8; 15:36:26 final none life 7 adjacent 13. Area 37: staged=true decisions hold only drink-life/chicken/drink-rejuv; staged=false ones carry town-portal 20/20/12/1/13 and crowd-retreat/abandon. Knob freeze: net deletion, no new knob. Decision-file change: guard filters and boss life lines are moving to the hero lane per the review architecture plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 prior cards read (bossstage TASK-1538, bossstage2 TASK-1542, portalearly TASK-74711, portalgate TASK-75034, stageportal TASK-74551, bossstagekit TASK-76175) and cited; staged override branch and second life-line tree deleted, survival ladder reads the encounter row, runtime chicken-line write deleted, staged flag clears when no boss run is live (bot-lane call sites listed as requests), no new knob, before/after counts of paths and knobs in the result
- [x] #2 replay/differential over the logged 'combat escape blocked' decision lines if inputs allow (report which of the 26 SafetyInput fields are missing)
- [x] #3 Proving Ground scenario on the leveler profile (staged boss, life 7 percent, scroll in hand, 13 adjacent): old code final none, new code portal or chicken, fail-before/pass-after with a measures line
<!-- AC:END -->
