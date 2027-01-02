---
id: TASK-76384
title: 'stagedfix: review findings D1-1 D1-2 D5-2 D4-1 on stagedladder (portal-early vs nearly-dead boss, Hell chicken line, hardcore, row-line tests), net deletion or zero, no new knob'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T23:24:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69564000
card: "stagedfix"
serves: "evidence"
no_milestone: "review follow-up epic-decisiontree, before att5"
branch: agent/stagedfix
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/fighter.go"
  - "internal/combat/stagedfix_test.go"
  - "internal/boss/run.go"
  - "docs/boss-staging.md"
  - "docs/stagedladder.md"
  - "internal/boss/encounter.go"
  - "internal/boss/encounter_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage_test.go"
  - "internal/bot/stagedburst_test.go"
result: "D1-1 BossFinish skips portal-early for a nearly dead boss (Fighter.SetStagedFinish, FightTuner.BossSurvival(chickenPct, finishBossPct)); D1-2 kept as owner intent (row line replaces Hell too), doc fixed, Hell tested; D5-2 hardcore keeps max(row, mode line), tested at 20 percent; D4-1/D4-3/D5-4 row-vs-field Fighter test both ways and a staged burst test. Counts: decision paths +1 here (the BossFinish skip, one setter and one BossSurvival parameter), knobs +0/-0; together with stagedladder (9 staged decision paths deleted, TASK-76348) that is net -8 decision paths, knobs +0/-0: the +1 is the fix review item D1-1 asks for, counted as one change with stagedladder (coordinator 2027-01-03). Not verified live."
evidence: "go test -p 1 -short ./internal/combat ./internal/boss ./internal/bot ./cmd/d2bot"
exclusive: []
contracts: []
updated_date: '2027-01-02 00:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review ~/.cache/tick/review-stagedladder-2027-01-03.md (ultracode, 2 skeptics per finding). Items 1-4 in one branch; 5 (Staged() with Behaviour 0, fight.go:308 castguard.go:175 hard.go:101 global line, the two +10 thresholds) and 6 (chickenpct stance ordering, stale texts, hell.go hellChickenFloor 25 vs safety.go 10, config_hash) follow. Knob freeze: no new knob, net deletion or zero, before/after counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D1-1: portal-early skipped when the boss is nearly dead (bossNearlyDead/NoRetreatBossPct passed into SafetyInput), test Barbarian + Sorceress
- [x] #2 D1-2: staged run overwrites both ChickenPct and ChickenHellPct with the row line per owner intent: fix docs/boss-staging.md:38, add a Hell staged test, do not silently lower Hell
- [x] #3 D5-2 hardcore: add modes.hardcore rows for the Andariel encounter or keep max(row, modevars line) in hardcore, tested at 20 percent
- [x] #4 D4-1/D4-3/D5-4: Fighter-level test where row line and field line differ (row 20 vs field 10 and the reverse) and a staged potion burst becomes SafetyTownPortal, named in docs/stagedladder.md next to Q6
<!-- AC:END -->
