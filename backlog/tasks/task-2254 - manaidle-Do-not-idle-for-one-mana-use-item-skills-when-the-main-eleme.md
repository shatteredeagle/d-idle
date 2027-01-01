---
id: TASK-2254
title: 'manaidle: Do not idle for one mana; use item skills when the main element is immune'
status: Done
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
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/manaidle-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: rule 1 exists (a caster under resource.idleBasicClvl 12 with no mana potion uses the free basic attack, per internal/combat/classdata/earlyrules.json and docs/research/earlyrules-2026-12-05.md); rule 2 (item-granted skills on an immune boss) has no case in Normal Acts 1 and 2 and duplicates the immune-primary row of earlyrules (TASK-2049, parked). No measurement run. Closed by bclean-todo1 2026-12-20."
evidence: "internal/combat/classdata/earlyrules.json comment; docs/research/earlyrules-2026-12-05.md"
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
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: rule 1 exists (a caster under resource.idleBasicClvl 12 with no mana potion uses the free basic attack, per internal/combat/classdata/earlyrules.json and docs/research/earlyrules-2026-12-05.md); rule 2 (item-granted skills on an ...)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: rule 1 exists (a caster under resource.idleBasicClvl 12 with no mana potion uses the free basic attack, per internal/combat/classdata/earlyrules.json and docs/research/earlyrules-2026-12-05.md); rule 2 (item-granted skills on an ...)
<!-- AC:END -->
