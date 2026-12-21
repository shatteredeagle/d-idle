---
id: TASK-75336
title: 'goalpatch: goal.go reads the drink lines through the hero resolver'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T22:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69203000
card: "goalpatch"
no_milestone: "SoloLeveling drink alignment (owner D1-D5 follow-up, synthesis theme 3)"
branch: agent/goalpatch
lane: next
ship: on
evidence: "canary: deaths per arm not above control; potions bought per vh; bot log drink lines per class"
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab arm group: Runner drink lines of Sorceress/Amazon/Necromancer read 75/65 (from 55/25); deaths per arm not above control; potions bought per vh"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/goal_drink_sites_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of sldrink-one-bot (TASK-75297): the four goal.go sites (choresDue RecoveryKitTrip and HealingCapacity, lowLifeGate FieldHealHold, fieldVerdict FieldGate) read resource.FromEnv(knobs); they now read r.snapTuning(s), the same resolver the Fighter uses. ONE behaviour change: the Runner drink lines of Sorceress, Amazon and Necromancer go 55/25 -> 75/65 from the sldrink-rows profiles; the Paladin has no row and stays on the knobs (pinned by TestRunnerDrinkLinesFollowTheResolver). Done when the four sites use snapTuning and bot tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: lane-lab arm group: Runner drink lines of Sorceress/Amazon/Necromancer read 75/65 (from 55/25); deaths per arm not above control; potions bought per vh (live check)
<!-- AC:END -->
