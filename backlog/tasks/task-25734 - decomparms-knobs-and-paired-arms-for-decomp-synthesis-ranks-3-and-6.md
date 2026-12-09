---
id: TASK-25734
title: 'decomparms: knobs and paired arms for decomp synthesis ranks 3 and 6'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T15:59:00Z'
labels:
  - bot
  - feature
milestone: m-14
dependencies: []
priority: medium
ordinal: 25616000
card: "decomparms"
branch: agent/decomparms
lane: next
ship: dark
verified: U
owns:
  - "internal/combat/affix.go"
  - "internal/combat/danger.go"
  - "internal/combat/dangerwire.go"
  - "internal/combat/dangerhit.go"
  - "internal/combat/dangerhit.json"
  - "internal/combat/dangerhit_test.go"
  - "internal/combat/hard.go"
  - "internal/env/tuning_combat.go"
  - "tools/provingground/scenarios"
  - "tools/provingground/golden"
  - "data/seeds/heldout.d/decomparms.json"
  - "data/darklaunch"
  - "docs/knobs.md"
  - "docs/research/decomp-arms-2026-12-09.md"
exclusive: []
contracts: []
knob:
  - "combat.dangerHitClass"
result: "Knobs combat.dangerHitClass and combat.packDangerNormal (default 0, zero-diff tests for Paladin and Sorceress), six paired Earned rows (seeds 4700 to 4717, 4 per row), design note docs/research/decomp-arms-2026-12-09.md. Ranks 5 and 7 skipped (no adapter; premise already fixed). Not run, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knobs default 0, zero-diff tests for two classes
- [x] #2 six arm rows, seeds registered, validate clean
- [x] #3 design note per arm
<!-- AC:END -->
