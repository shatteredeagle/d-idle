---
id: TASK-2027
title: 'mercdrink: merc potion line A/B at 50 against 75 in the Andariel arena'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-21
dependencies: []
priority: medium
ordinal: 2027000
card: "mercdrink"
branch: agent/mercdrink
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "docs/probes/mercdrink-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay gives the merc a potion below 75 percent (Core/Globals.js:591); ours is merc.potionLifePct 50, and the merc died during the run in 3 of 8 anatomy cells. Done when: the A/B states merc deaths in the fight window and hero potions used at both lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 arena A/B with a living merc, 10 seeds per arm, knob only (merc.potionLifePct), no Go change
<!-- AC:END -->
