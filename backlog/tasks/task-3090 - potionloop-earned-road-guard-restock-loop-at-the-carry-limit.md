---
id: TASK-3090
title: 'potionloop: the road guard no longer loops a restock when its healing floor equals the carry limit'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T20:30:00Z'
updated_date: '2026-12-06T20:30:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 735000
card: "potionloop"
no_milestone: "release gate earned-leveling path"
branch: agent/slbuilds
lane: now
verified: live
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/supply/solve.go"
  - "internal/supply/solve_test.go"
  - "internal/task/world.go"
  - "internal/task/route.go"
  - "internal/task/kitslack_test.go"
  - "internal/bot/routeguard.go"
evidence: "offline: go test -p 1 ./internal/supply ./internal/task ./internal/bot. Diagnosis from the bot log of job 20261206-130258-15146c-f330f8 (shop visits end exactly at the clamped floor; the first drink re-closes the road). Live fresh-Paladin proof: see result. Cleanup 2026-12-20: box 2 satisfied by night-2026-12-16.run1 seed 6102 (andyrecert row level.fresh-andariel-b-recert, Paladin, setup EARNED, run_label Earned, writes after start 0, bot 6279428cb, verdict GREEN, quest board step Kill Andariel at clvl 18): the route guard cleared and the Andariel fight started."
result: "Diagnosis: the Andariel kit floor (8) is clamped to the carry limit (belt plus 2 pack = 6, or 5 for a belt with a mana column); the shop buys to exactly that, the first fight drinks one and 'blocked tower/monastery (5 healing potions < 6)' closes the road again, so the hero restocks and farms in a loop (gold was not the limit). Fix: a clamped floor sets KitPlan.HealingSlack=1 and the road guards (task.kitWhyAt) forgive that one potion; the boss gate stays strict. Data-free, class-agnostic, tested for Paladin and Sorceress. NOT verified live (no live run done by this agent)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: earned Paladin runs sat at clvl 19-20 for 1500+ game minutes between town and the field. Done when: the guard clears after a restock and the hero starts the Andariel road.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Offline tests on two classes: clamped floor forgives one potion, unclamped does not, below slack still blocks
- [ ] #2 Live fresh-Paladin run on the Mac lab clears the guard (writes after start 0)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
