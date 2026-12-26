---
id: TASK-75889
title: 'runsai: Runs() reads the decomp AI table (knob combat.runsByAI, dark)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T07:54:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69405000
card: "runsai"
no_milestone: "decomp verify q2 finding 2026-12-26, coordinator"
branch: agent/runsai
lane: next
ship: dark
verified: U
owns:
  - "internal/combat/threat.go"
  - "internal/combat/runsai_test.go"
  - "internal/combat/classdata/runai.json"
  - "tools/runai/gen.py"
  - "internal/combat/danger.go"
  - "internal/combat/dangerwire.go"
  - "internal/combat/fight.go"
  - "internal/combat/threat_test.go"
  - "internal/env/tuning_combat.go"
  - "data/darklaunch/combat.runsByAI.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "combat.runsByAI"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Runs table-driven behind combat.runsByAI (default 0 = today)
- [ ] #2 rig tests: never/always/conditional/unknown, danger approach speed
- [ ] #3 dark-launch row, knobs.md, config hash
<!-- AC:END -->
