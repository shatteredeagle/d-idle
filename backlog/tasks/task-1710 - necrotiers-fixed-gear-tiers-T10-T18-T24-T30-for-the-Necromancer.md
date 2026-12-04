---
id: TASK-1710
title: 'necrotiers: fixed gear tiers T10 T18 T24 T30 for the Necromancer'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: high
ordinal: 746000
card: "necrotiers"
branch: agent/necroready
lane: later
verified: U
owns:
  - "data/gearTiers/necromancer.json"
  - "docs/research/fixed-loadouts-necromancer-2026-12.md"
evidence: docs/research/necromancer-readiness-2026-12.md
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no data/gearTiers/necromancer.json exists, so every arena row or pre.gear_tier row for the class fails with "no gear tier table" (internal/scenario/geartier.go LoadGearTierFile). Done when: the tiers exist as data. Source: docs/research/necromancer-readiness-2026-12.md section 4, card 1 (first of the Andariel chain). Build-flexibility: the tier file is per class data; no class literal in Go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 data/gearTiers/necromancer.json loads and ResolveGearTier resolves Necromancer/T10 and Necromancer/T18 (T24 and T30 optional); every item code is tagged V from the 1.14d tables in the research doc, items the class cannot wear (strength) are listed in gaps
- [ ] #2 no entry gate number is copied from the Sorceress or Paladin rows: entry blocks are absent or tagged U with the arena card as their owner
- [ ] #3 go test ./internal/scenario -run GearTier -p 1 passes; the doc says what is Necromancer-specific (wand or staff, necromancer shield, caster belt) and where the data lives
<!-- AC:END -->
