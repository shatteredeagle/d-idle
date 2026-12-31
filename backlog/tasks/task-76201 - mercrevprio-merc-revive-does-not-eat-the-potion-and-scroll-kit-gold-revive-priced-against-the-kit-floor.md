---
id: TASK-76201
title: 'mercrevprio: merc revive does not eat the potion and scroll kit gold; revive priced against the kit floor'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T22:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69538000
card: "mercrevprio"
serves: "player:the hero keeps potions and portal scrolls when the merc keeps dying"
branch: agent/mercrevprio
lane: next
ship: on
verified: U
evidence: "go test -count=1 -short -p 1 ./internal/merc ./internal/survival ./internal/env ./cmd/d2bot; TestReviveKitFloor, TestReviveBackoff, TestReviveKitFloorAndBackoff"
owns:
  - "internal/survival/revive.go"
  - "internal/survival/revive_test.go"
  - "internal/survival/sleconrevive_test.go"
  - "internal/merc/policy.go"
  - "internal/merc/knobs.go"
  - "internal/merc/logs.go"
  - "internal/merc/playerrevive.go"
  - "internal/merc/policy_test.go"
  - "internal/merc/farm_test.go"
  - "internal/merc/farmbudget_test.go"
  - "internal/merc/logs_test.go"
  - "internal/merc/kitfloor_test.go"
  - "internal/env/tuning_merc.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercwire_test.go"
  - "cmd/d2bot/survivalwire.go"
  - "release/gates.json"
exclusive: []
contracts: []
result: "merged, not verified live: revive keeps the kit floor (merc.reviveKitPct 100) and a merc dying within merc.quickDeathSec of a revive, merc.quickDeathCap times, backs off merc.backoffMin minutes; not verified live."
updated_date: '2026-12-31 00:53'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barbarian seed 129494 (docs/barbswarm.md on agent/barbswarm, lane-hero): purse about 0 all run; TP scrolls 110-123k gold, Minor Healing 90k, merc revives 46-67k (46-85 revives, each merc dying again). Revive spends the gold the kit needs. Scope: the revive decision (internal/survival/revive.go Ledger.Revive) is priced against the kit floor (potions plus scrolls for the next trip) and refuses or defers a revive that would leave the kit unaffordable, with a log line saying why; a merc that dies right after revive repeatedly backs off. Two-build tested, config gates alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ledger.Revive refuses or defers a revive that leaves less gold than the kit floor, with a log line naming the floor
- [x] #2 a merc that died within a short window after its last revive backs off (data: window and cap in config, default from the study)
- [x] #3 Tested for Sorceress and Paladin; go test -count=1 -short -p 1 ./internal/survival; preflight clean; result says merged, not verified live
<!-- AC:END -->
