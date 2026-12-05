---
id: TASK-1710
title: 'necrotiers: fixed gear tiers T10 T18 T24 T30 for the Necromancer'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
updated_date: '2026-12-05T02:40:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: high
ordinal: 746000
card: "necrotiers"
branch: agent/necrotiers
lane: later
verified: offline
owns:
  - "data/gearTiers/necromancer.json"
  - "docs/research/fixed-loadouts-necromancer-2026-12.md"
  - "internal/scenario/geartier.go"
  - "internal/scenario/geartier_test.go"
  - "internal/scenario/geartier_necro_test.go"
  - "cmd/d2scenario/bossarena_test.go"
evidence: docs/research/necromancer-readiness-2026-12.md
controls: "free: data and offline tests only, no measured run; entry blocks tagged U, the arena card necroarena measures"
result: "data/gearTiers/necromancer.json (T10 T18 T24 T30, white shop bases fitted to strength 15/35/47 of both candidate tables, tagged-U entry placeholders); the loader refuses a tier without weapon, torso, head, gloves, feet or belt; verified offline, not live"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no data/gearTiers/necromancer.json exists, so every arena row or pre.gear_tier row for the class fails with "no gear tier table" (internal/scenario/geartier.go LoadGearTierFile). Done when: the tiers exist as data. Source: docs/research/necromancer-readiness-2026-12.md section 4, card 1 (first of the Andariel chain). Build-flexibility: the tier file is per class data; no class literal in Go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/gearTiers/necromancer.json loads and ResolveGearTier resolves Necromancer/T10 and Necromancer/T18 (T24 and T30 optional); every item code is tagged V from the 1.14d tables in the research doc, items the class cannot wear (strength) are listed in gaps
- [x] #2 no entry gate number is copied from the Sorceress or Paladin rows: entry blocks are absent or tagged U with the arena card as their owner
- [x] #3 go test ./internal/scenario -run GearTier -p 1 passes; the doc says what is Necromancer-specific (wand or staff, necromancer shield, caster belt) and where the data lives
<!-- AC:END -->
