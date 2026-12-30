---
id: TASK-76201
title: 'mercrevprio: merc revive does not eat the potion and scroll kit gold; revive priced against the kit floor'
status: Proposed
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
evidence: log 'merc revive' lines vs purse in a boss run; go test ./internal/survival -run Revive
verified: U
owns:
  - "internal/survival/revive.go"
  - "internal/survival/revive_test.go"
exclusive: []
contracts: []
result: "not started: card only, scoped by lane-bot; not verified live."
partial: true
partial_reason: "card only; code not started"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barbarian seed 129494 (docs/barbswarm.md on agent/barbswarm, lane-hero): purse about 0 all run; TP scrolls 110-123k gold, Minor Healing 90k, merc revives 46-67k (46-85 revives, each merc dying again). Revive spends the gold the kit needs. Scope: the revive decision (internal/survival/revive.go Ledger.Revive) is priced against the kit floor (potions plus scrolls for the next trip) and refuses or defers a revive that would leave the kit unaffordable, with a log line saying why; a merc that dies right after revive repeatedly backs off. Two-build tested, config gates alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Ledger.Revive refuses or defers a revive that leaves less gold than the kit floor, with a log line naming the floor
- [ ] #2 a merc that died within a short window after its last revive backs off (data: window and cap in config, default from the study)
- [ ] #3 Tested for Sorceress and Paladin; go test -count=1 -short -p 1 ./internal/survival; preflight clean; result says merged, not verified live
<!-- AC:END -->
