---
id: TASK-2123
title: 'kolbotsorcmeasure: arena runs: Meteor lead, Nova, immune fallback order, Static Field mana guard'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
  - parked
milestone: m-6
dependencies: []
priority: low
ordinal: 747000
card: "kolbotsorcmeasure"
branch: agent/kolbotsorcmeasure
lane: parked
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "docs/probes/kolbot-sorceress-arena-2026-12.md"
exclusive: []
controls: "TODO"
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Meteor, Nova and the Duriel and Mephisto cells are final-build and Act 2 to 3 questions; Mephisto is Act 3 (frozen) and the Sorceress is not green in Act 1 yet (docs/probes/sorceress-deaths-2026-12-18.md). Unpark when a Sorceress final build is played or the Sorceress reaches Duriel earned."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Four open Sorceress questions from the Kolbot read. Meteor lead frames (12 frames, U) and radius 4 in sorceress/meteor; Nova in sorceress/nova; the order of the tail of the cold band when a cold immune pack stands there (Kolbot picks a different element at slot 5, Attacks/Sorceress.js:25-42); Static Field only when mana is above three casts (SoloPlay SorceressAttacks.js:150). Variable control checklist applies (docs/process/variable-control.md); n at least 8 per cell. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 controls: filled before the first run
- [ ] #2 Meteor lead 0, 8, 12, 16 frames: hit share and kills per mana
- [ ] #3 Cold immune pack cell: current order against fire first and lightning first
- [ ] #4 Static Field mana guard on and off at Duriel and Mephisto cells
- [ ] #5 Result states what stays dark and what graduates
<!-- AC:END -->
