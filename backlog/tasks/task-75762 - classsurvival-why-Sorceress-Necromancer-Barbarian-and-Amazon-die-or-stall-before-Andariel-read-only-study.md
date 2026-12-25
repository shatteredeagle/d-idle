---
id: TASK-75762
title: >-
  classsurvival: why Sorceress, Necromancer, Barbarian and Amazon die or stall
  before Andariel (read-only study)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T21:12:00Z'
updated_date: '2026-12-24T22:37:00Z'
labels:
  - bot
  - research
  - lane-hero
dependencies: []
priority: high
ordinal: 69369000
card: "classsurvival"
no_milestone: "owner objective: every class proven = enters Act 2 earned (coordinator 2026-12-24)"
branch: agent/classsurvival
lane: next
verified: U
partial: false
result: "done, research only: docs/research/class-survival-2026-12-24.md; no play code, knob or data changed; not verified live (read from arm logs). Fire Ball table killed Andariel 2 of 2 (28 and 39 deaths) against Nova 0 of 2 (72 and 71); Barbarian dies of no-potion low-life walks, Amazon and Necromancer stall on melee-range Attack and mana; 8 ranked changes tagged NEEDS OWNER."
evidence: "zstd -dc of the arm bot logs (read only) with a python reader for death, fight, engage and split lines; the counts and the sources are in the doc sections 1 to 6 and 9"
owns:
  - "docs/research/class-survival-2026-12-24.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner objective, every class proven means it enters the next act earned. Proven: Paladin, Assassin, Druid. Not proven: Sorceress, Necromancer, Barbarian, Amazon. Read-only study from lane-lab arm logs; output is the research doc only. Done when the three boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/class-survival-2026-12-24.md: per class (Sorceress R1 6704, Fire Ball vs Nova 6113/6114, Amazon 6217, Necromancer 6708, Barbarian if an arm exists) the top death causes with V counts read from the arm logs
- [x] #2 per class: what the hero was doing at death (potion, mana, kite, resist state from the character died lines), and which hero-lane knob or table would change it
- [x] #3 ranked list of changes tagged NEEDS OWNER; no play code changed
<!-- AC:END -->
