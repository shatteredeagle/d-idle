---
id: TASK-75525
title: >-
  amazonrebuy: poverty rebuy also fires when the worn weapon cannot use the
  build's skills
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T07:43:00Z'
updated_date: '2026-12-23T12:03:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69288000
card: "amazonrebuy"
no_milestone: "hero fix 4, lower priority"
branch: agent/amazonrebuy
lane: next
verify: live
verified: U
result: "merged, not verified live: Rebuy (town) also buys a build-fitting launcher over a worn weapon the build main_attack cannot use (SkillHandsOK on gear.MainAttackAt); the bot trigger rebuyDue still needs Naked (hot-file patch in the report)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run whose hero wields a melee weapon buys a bow without dying first"
started: 2026-12-23
owns:
  - "internal/town/rebuy.go"
  - "internal/town/rebuy_weapon_test.go"
evidence: "go test -p 1 ./internal/town ./internal/gear ./internal/combat ok; effcfg --app --check holds config 91c76e41246d (unchanged)"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
from docs/probes/amazoncast-cause-2026-12-23.md (agent/amazoncastbug 80cecfcdb0; cause V: the Amazon never wielded a bow, so every bow skill was dropped by gearFilter and she cast plain Attack: 155400 hits in run R). Coordinator order 2026-12-23: bot lead cuts the hero-lane cards, the coordinator briefs hero workers. The bot half is TASK-75521 amazonlauncher (leveler slotsFor + main_attack rows). Lower priority than the buildNames and loot cards. Owns is a guess (internal/town/rebuy.go): the worker greps the poverty rebuy and widens owns inside the hero lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the town rebuy trigger fires when the worn main-hand weapon cannot use the active build's skills (data: main_attack / class launcher need), not only when the hero is naked; find the real file (the study cites run L log line 872532, the poverty rebuy that bought a Light Crossbow) and put it in owns; test on two classes
- [x] #2 effcfg --app --check reported
- [ ] #3 Live check: an earned Amazon run whose hero wields a melee weapon buys a bow without dying first (live check)
<!-- AC:END -->
