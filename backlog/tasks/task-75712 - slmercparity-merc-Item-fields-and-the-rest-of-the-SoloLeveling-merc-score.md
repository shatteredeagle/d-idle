---
id: TASK-75712
title: 'slmercparity: merc Item fields and the rest of the SoloLeveling merc score'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T01:19:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75597
priority: high
ordinal: 69346000
card: "slmercparity"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercparity
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/merc/types.go"
  - "internal/merc/gear.go"
  - "internal/merc/gear_test.go"
  - "docs/merc.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to slmercgear (TASK-75597): add merc.Item fields for the SoloPlay mercscore terms not ported (IAS, attack rating, crushing blow, open wounds, life leech, faster hit recovery, regen, Str, Dex, all skills, per-element resists, elemental damage, Conviction/Meditation/Fade auras, Amplify/Decrepify on-hit), per-element resist weights instead of the 1.625 mean stand-in, secondary damage block for Desert and Act 5 mercs, runeword-base penalty, and fix the stale docs/merc.md line 18. Done when: fields plus weights match DynamicTiers.js mercscore on two merc types.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Item fields and weights ported, two merc types tested
- [ ] #2 docs/merc.md line 18 updated
<!-- AC:END -->
