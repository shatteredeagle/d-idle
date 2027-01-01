---
id: TASK-76279
title: 'mercbroke: merc-down leave does not fire a town portal when revive/rehire is unaffordable'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T16:07:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69553000
card: "mercbroke"
serves: "evidence"
no_milestone: "hero lane fix from G1 Barbarian town-bounce finding"
branch: agent/mercbroke
lane: next
verified: U
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
  - "internal/merc/farm.go"
  - "internal/merc/farm_test.go"
  - "docs/mercbroke.md"
exclusive: []
contracts: []
result: "merged, not verified live: merc-down crowd leave returns SafetyNone when carried+stash gold is under merc.ReviveNeed(ReviveCost(merc level)); skip logged once a minute. Tests: Sorceress and Barbarian."
evidence: "go test -p 1 ./internal/combat ./internal/merc (TestMercDownLeaveNeedsReviveGold)"
updated_date: '2027-01-01 16:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence ~/.cache/lane-bot/g1-town-bounce-2027-01-01.md: 129550 log 'merc: down in a crowd, leaving action=town-portal' 5 s after a town visit with gold 36; the leave burns the only scroll, town cannot revive, the next field visit repeats. Done when the leave needs affordability (merc.ReviveCost vs gold) and a test pins it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 merc-down leave (mercfield.go:76) returns SafetyNone when revive/rehire gold is unaffordable, test with Sorceress and Barbarian
- [x] #2 affordable case and Alive merc unchanged; log line names the skip
<!-- AC:END -->
