---
id: TASK-2028
title: 'shrinewell: use shrines and wells met on the walk, by rule'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
milestone: m-16
dependencies: []
priority: medium
ordinal: 2028000
card: "shrinewell"
branch: agent/shrinewell
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "internal/bot/shrine.go"
  - "internal/bot/shrine_test.go"
  - "docs/probes/shrinewell-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kolbot takes health, mana, refilling and experience shrines and wells by rule while walking (core/Misc.js:560-835); ours uses none, so free healing and experience are left on the road. Done when: a rule table exists, the walk count per game is measured, and a Fake test takes a shrine only when the rule says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lab read first: count shrines and wells per Act 1 game from the existing area metrics before any code
- [ ] #2 rule table test with shrine ids, two classes
<!-- AC:END -->
