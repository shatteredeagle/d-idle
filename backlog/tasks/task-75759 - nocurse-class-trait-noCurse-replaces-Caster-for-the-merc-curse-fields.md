---
id: TASK-75759
title: 'nocurse: class trait noCurse replaces Caster for the merc curse fields'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T19:36:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69369000
card: "nocurse"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-24)"
branch: agent/lanecards1224b
lane: next
verified: U
owns:
  - "internal/d2/classtraits.json"
  - "internal/d2/classtraits.go"
  - "internal/d2/classtraits_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 classtraits.json gets a noCurse trait: true for Sorceress, Necromancer and Assassin, false for the rest (V: DynamicTiers.js:89 @6ce7462); today Caster is true for Sorceress, Necromancer, Druid and false for Assassin, which does not match
- [ ] #2 A test over every class pins the noCurse set to those three and Caster unchanged; an unknown class returns the error that names it, no silent Sorceress fallback
- [ ] #3 The card result says what is verified live and what is not; the caller that zeroes the curse fields (d2dmerc FillScore caller, hero lane) is named as a follow-up card, not edited here
<!-- AC:END -->
