---
id: TASK-75434
title: 'bossgold: a boss run does not start or restart with a purse below one potion and one portal scroll'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-22T19:47:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69240000
card: "bossgold"
no_milestone: "bot lane fix on the necrogate follow-up"
lane: next
verify: live
verified: U
result: 'merged, not verified live: KillBoss holds a restart (needs_gold_farm) when the belt has no healing and gold plus stash is under resource.kitPotionGold + kitTPGold; offline tests on Sorceress, Paladin, Necromancer'
evidence: 'go test -p 1 -run TestBossRestartHold|TestKillBossRestartHeld ./internal/bot; branch agent/goalgold'
branch: agent/goalgold
live_check: 'a necro Andariel arm shows no boss decision with potions 0 and gold below 60'
owns:
  - "internal/bot/bossgold.go"
  - "internal/bot/bossgold_test.go"
  - "internal/bot/task.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/belthp-rootcause-2026-12-22.md. 11 of 12 zero-potion boss decisions in arm 2863 had gold 0 to 45; each portal retreat costs a scroll, each restart rebuilds the runner. No existing card covers a gold-aware restart check. Needs the coordinator's call against owner decision D1 (no kit gate on the board): this card asks a purse floor at the door only after a retreat or death, not a new board gate. Wiring into internal/bot/goal.go (hot file) goes in as a patch in the report. Done when: offline test passes; live check open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 offline test on Sorceress and Necromancer: the staging/restart check holds with a hold (needs_gold_farm) when gold < healing price + TP price and the belt has no healing
- [ ] #2 Live check: a necro Andariel arm shows no boss decision with potions 0 and gold below 60 (live check)
<!-- AC:END -->
