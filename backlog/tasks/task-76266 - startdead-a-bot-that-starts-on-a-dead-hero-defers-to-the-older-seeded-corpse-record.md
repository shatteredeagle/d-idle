---
id: TASK-76266
title: 'startdead: a bot that starts on a dead hero defers to the older seeded corpse record'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T04:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69555000
card: "startdead"
serves: "evidence"
no_milestone: "lab corpse row (TASK-76213/76260) needs a start-dead bot to retrieve the staged body"
branch: agent/startdead
lane: now
verified: U
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/bot/deathlog.go"
  - "internal/bot/observe.go"
  - "internal/bot/startdead_test.go"
result: "merged, not verified live: a start-dead bot writes an unknown-value record (DeathRecord.Unknown) and retrievalDecision defers to the older seeded record; unit-proven on Sorceress and Paladin"
evidence: "go test -p 1 -run TestStartDead ./internal/bot; before the fix the decision was ok=false why=corpse skipped (nothing on it) with value 0, pos 0,0"
exclusive: []
contracts: []
updated_date: '2027-01-01 06:14'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read: observe.go recordDeath builds from the last living snapshot; a start-dead bot has none, so CorpseValue 0 and Pos 0,0; retrievalDecision would refuse. recovery.target already means the older gear corpse (gearCorpseAge 2 h). Make the empty record defer to the older record. Spiral guard must not count the empty start-dead record toward a ban on its own. No class literals. Done when tests pass and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a first snapshot that is already dead writes a death record marked unknown-value (no last living snapshot) and retrievalDecision defers to the older record holding the gear instead of refusing on value 0
- [x] #2 unit test on two builds proves it (first snapshot dead in area 4 plus an older seeded record value 1500)
<!-- AC:END -->
