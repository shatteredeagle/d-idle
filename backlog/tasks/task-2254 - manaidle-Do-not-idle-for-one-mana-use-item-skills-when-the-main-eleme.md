---
id: TASK-2254
title: 'manaidle: Do not idle for one mana; use item skills when the main element is immune'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2254000
card: "manaidle"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
lane: later
verified: U
owns:
  - "docs/research/manaidle-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Kolbot-SoloPlay issues #31 (necro waits for 1 mana) and #50 (item skills ignored on a cold immune boss). Done when: the measurement below is run and written up.

Rule: below clvl 12 a caster with no mana potion switches to its free basic attack instead of waiting; when the main element is immune and an item grants a usable skill, use it.

No-regression check: Arena clvl 5 to 10 caster: idle seconds per kill and kills per game minute before and after; the second must not fall.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded
- [ ] #2 Result and a proposal for the plan data or profile, not made in this card
<!-- AC:END -->
