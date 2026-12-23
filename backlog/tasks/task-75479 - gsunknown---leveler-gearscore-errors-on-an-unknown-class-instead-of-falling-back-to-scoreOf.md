---
id: TASK-75479
title: >-
  gsunknown: leveler gearscore errors on an unknown class instead of falling
  back to scoreOf
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T01:52:00Z'
updated_date: '2026-12-23T04:34:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69264000
card: "gsunknown"
branch: agent/gsunknown
result: 'merged, not verified live. An unknown class makes gearState, Equip, the shop and CheckPlayerEquip/PlayerEquip return an error naming it; SwapsFor (no error path) logs it and plans nothing'
evidence: 'go test -p 1 ./internal/leveler (TestRescoreGearUnknownClass: Sorceress, Paladin, Class(99))'
lane: next
verified: U
owns:
  - "internal/leveler/gearscore.go"
  - "internal/leveler/gearscore_unknown_test.go"
  - "internal/leveler/playerequip.go"
  - "internal/leveler/playerequip_test.go"
  - "internal/leveler/shop.go"
  - "internal/leveler/shop_test.go"
  - "internal/leveler/equip.go"
  - "internal/leveler/equip_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: internal/leveler/gearscore.go (about line 67) logs a warning and falls back to scoreOf when the gearscore package rejects a class; AGENTS.md Build flexibility says never fall back silently for an unknown class, return an error that names it. Note: the audit called this lane hero, lanes.tsv puts internal/leveler/ in lane bot. Done when: the unknown class path returns an error naming the class and a test covers it. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An unknown class makes the leveler gear score path return an error naming the class, no scoreOf fallback
- [x] #2 Test for the unknown class and one known class other than the Sorceress
<!-- AC:END -->
