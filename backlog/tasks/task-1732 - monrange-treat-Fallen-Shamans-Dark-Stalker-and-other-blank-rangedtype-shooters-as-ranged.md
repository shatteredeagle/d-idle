---
id: TASK-1732
title: 'monrange: treat Fallen Shamans, Dark Stalker and other blank-rangedtype shooters as ranged'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-04T19:40:00Z'
updated_date: '2026-12-04T19:40:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 738000
card: "monrange"
no_milestone: "from monfid1 bot findings"
lane: next
owns:
  - "internal/combat/threat.go"
  - "internal/combat/fight.go"
  - "internal/data/monsters.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
monstats rangedtype is blank for 20 of 53 missile-firing Act 1/2 rows (four Fallen Shamans, Dark Stalker, Blood Raven, Andariel, Greater Mummies, Sand Maggots), so ShooterPeak (threat.go:145) and the kite filter (fight.go:929) treat them as melee. Derive 'shoots' from MissA/skill rows instead of rangedtype. HIGH: matches the owner's observation that the bot mishandles enemies. Source: docs/research/act1-monster-fidelity-2026-12-04.md section 8. Build flexibility: the fix is data (a row or field in the monster table or combat profile), never a monster name or class check in Go; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is implemented from data and a unit test covers it for two builds
- [ ] #2 The card result says what is verified live and what is not
<!-- AC:END -->
