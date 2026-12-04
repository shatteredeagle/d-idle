---
id: TASK-1618
title: 'sorcfields: Sorceress leveler starts a fresh game instead of poor Act 1 fields'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-04T13:50:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 732000
card: "sorcfields"
no_milestone: "bot-fix follow-up of act1curve"
branch: agent/sorcfields
lane: next
ship: on
evidence: "minute log: clvl 15-20 Sorceress minutes in Black Marsh, Crypt, Stony Field, Dark Wood fall; a fresh game follows a cleared Catacombs"
verified: U
owns:
  - "internal/bot/plan.go"
  - "internal/bot/freshratio_test.go"
  - "internal/levelplan/levelplan.go"
  - "internal/plandata/levelplan-normal.json"
  - "docs/research/sorcfields-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 failing test first: Sorceress picks a poor open field with the Catacombs cleared
- [ ] #2 fresh_xp_ratio per class row (data), Pick refuses poor fallback so a fresh game starts
- [ ] #3 lab before/after clvl 14 to 18 game minutes
<!-- AC:END -->
