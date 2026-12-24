---
id: TASK-75759
title: 'nocurse: class trait noCurse replaces Caster for the merc curse fields'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T19:36:00Z'
updated_date: '2026-12-24T21:45:00Z'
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
result: "built and unit-tested, not verified live: d2.ClassTraits.NoCurse (classtraits.json: Sorceress, Necromancer, Assassin true) and d2.NoCurseFor(class) with an error naming an unknown class; Caster unchanged. Build-specific data lives in classtraits.json. Follow-up (hero lane, not filed here): the caller of d2dmerc.FillScore must zero the four curse fields via NoCurseFor instead of Caster"
evidence: "go test -p 1 ./internal/d2 (TestNoCurseTrait)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 classtraits.json gets a noCurse trait: true for Sorceress, Necromancer and Assassin, false for the rest (V: DynamicTiers.js:89 @6ce7462); today Caster is true for Sorceress, Necromancer, Druid and false for Assassin, which does not match
- [x] #2 A test over every class pins the noCurse set to those three and Caster unchanged; an unknown class returns the error that names it, no silent Sorceress fallback
- [x] #3 The card result says what is verified live and what is not; the caller that zeroes the curse fields (d2dmerc FillScore caller, hero lane) is named as a follow-up card, not edited here
<!-- AC:END -->
