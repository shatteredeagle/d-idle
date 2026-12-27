---
id: TASK-75897
title: 'attemptcause: boss attempt class reads the cancel cause (empty belt, no progress, death)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T14:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69407000
card: "attemptcause"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/attemptcause
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "boss run lines of a lab Andariel arm: no class void/harness line whose cancel cause is safety drink-life, no progress or character died"
started: 2026-12-26
owns:
  - "internal/attempt/attempt.go"
  - "internal/attempt/attempt_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/boss_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (V, 2007 Andariel boss runs in 36 night arms, the boss run cancelled from outside log line): every cancel carries a bot cause, none comes from the lab: town trip due 690, safety town-portal 595, safety drink-life 363, character died 137, crowd-abandon 131, no progress 56, chicken 21, level change 13, stop 1. attempt.Classify reads Cancelled for everything the OwnExit set misses, so 363 drink-life (the belt column was empty, reflexDrink returned ErrNeedsAction) and 56 no-progress read void/harness, and 137 deaths read misfire/retreat (the death rule never runs). A void class tells the reader to rerun the seed; these are the bot's own supply and stall misses. Done when the classes follow the cause. No play change: logging and classification only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 attempt.Input carries the bot cancel cause; a safety drink-life cancel (belt empty) classes behaviour/misfire/heal, a no-progress or fight-stall cancel classes behaviour/stall, a character-died cancel goes through the death rule; level-change re-plan and stop requested stay void/harness
- [ ] #2 two-class table test (Sorceress and Barbarian) over each cause; go vet and go test -p 1 ./internal/attempt ./cmd/d2bot pass
- [ ] #3 Live check: boss run lines of a lab Andariel arm: no class void/harness line whose cancel cause is safety drink-life, no progress or character died (live check)
<!-- AC:END -->
