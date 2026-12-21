---
id: TASK-2130
title: 'kolbotrecast: enable recast rows on poisonnova and javelin behind a knob'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-ops
  - parked
milestone: m-6
dependencies: []
priority: low
ordinal: 754000
card: "kolbotrecast"
branch: agent/kolbotrecast
lane: parked
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "data/darklaunch/combat.recastRows.json"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Kolbot skill-matrix card (2026-12-05) for skills of final builds (clvl 24 and up), outside the Normal Act 1 and Act 2 work; Act 3 to 5 are frozen (owner 2026-12-14). The class's Act 1 path is its readiness audit docs/probes/act1-ready-necromancer-2026-12-20.md. Poison Nova and Lightning Fury are non-default final builds. Unpark when necromancer/poisonnova or amazon/javelin is played."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Recast rows exist (internal/combat/recast.go) and only two new builds use them. Kolbot casts Poison Nova at most every 2 s and Lightning Fury every 10 s. This card adds a knob (default 0) that switches the rows on for the existing necromancer/poisonnova and amazon/javelin builds, with the dark-launch row, and measures kills per mana on the arena. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knob combat.recastRows default 0 with [dark-launch] in its description and its data/darklaunch row (owner coordinator, review by within 3 days of the merge); the card then carries ship: dark and the knob: key
- [ ] #2 Arena pair: poisonnova with and without the 2 s row, javelin with and without Lightning Fury at 10 s
- [ ] #3 Result says graduate, tune or retire
<!-- AC:END -->
