---
id: TASK-75737
title: >-
  loopguards: copy the Amazon Andariel loop guards (maxPreAttackRetreats,
  retreatNeedsProgress) to the Barbarian, Necromancer and Sorceress rows
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T13:47:00Z'
updated_date: '2026-12-24T14:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69360000
card: "loopguards"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/loopguards
lane: next
verify: live
verified: U
result: "merged, not verified live: Barbarian, Necromancer and Sorceress Andariel rows get maxPreAttackRetreats 2 and retreatNeedsProgress true (data only; values U, copied from the Amazon row); config hash unchanged 3bfa54b6a527 (V effcfg --app before and after)"
evidence: "the worker host: go test -short ./internal/boss TestAndarielLoopGuardsShipped (Sorceress, Barbarian, Necromancer rows, unscoped row unchanged)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab Barb or Necro arm shows fewer pre-attack retreats per Andariel run"
started: 2026-12-24
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/boss_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24 (retreat research item 3). Evidence: loop guards exist only on the Amazon row (encounters.json:46-47, card amazonretreatloop); Barb 6712 had 24 real retreat decisions over 50 runs, Necro 6708 4 over 11, mostly the 60% no-potion line. Pick values from the research doc and the Amazon precedent; say which are guesses (U). Data change in encounters.json: say whether config_hash changes. No class literals in Go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Barb, Necro and Sorc Andariel rows carry the guards with values from evidence, a test on two rows
- [ ] #2 Live check: lane-lab Barb or Necro arm shows fewer pre-attack retreats per Andariel run (live check)
<!-- AC:END -->
