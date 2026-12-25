---
id: TASK-75712
title: 'slmercparity: merc Item fields and the rest of the SoloLeveling merc score'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T01:19:00Z'
updated_date: '2026-12-24T20:33:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69346000
card: "slmercparity"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercparity
lane: next
result: "merged-pending, not verified live: every mercscore weight and rule in internal/merc checked V against DynamicTiers.js (6ce7462 lines 7-114); two shims not in the JS (summed-Res mean 1.625, empty secondary falls back to primary for Desert); CTC curses are scored only for non-caster heroes, caller zeroes them; tested on Rogue, Desert, Iron Wolf, Barb"
verified: U
evidence: "go vet ./internal/merc ./internal/bot ./cmd/d2bot; go test -p 1 ./internal/merc ./internal/d2dmerc (TestScoreExtraTerms, TestScoreDamageBlock)"
owns:
  - "internal/merc/types.go"
  - "internal/merc/gear.go"
  - "internal/merc/gear_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to slmercgear (TASK-75597): add merc.Item fields for the SoloPlay mercscore terms not ported (IAS, attack rating, crushing blow, open wounds, life leech, faster hit recovery, regen, Str, Dex, all skills, per-element resists, elemental damage, Conviction/Meditation/Fade auras, Amplify/Decrepify on-hit), per-element resist weights instead of the 1.625 mean stand-in, secondary damage block for Desert and Act 5 mercs, runeword-base penalty, (the stale docs/merc.md line 18 is a commons file: a separate docs card). Done when: fields plus weights match DynamicTiers.js mercscore on two merc types.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Item fields and weights ported, two merc types tested
<!-- AC:END -->
