---
id: TASK-75597
title: 'slmercgear: merc gear scored by SoloLeveling merc tiers (M11)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:28:00Z'
updated_date: '2026-12-24T02:06:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75478
priority: medium
ordinal: 69318000
card: "slmercgear"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercgear
lane: next
result: "merged, not verified live: merc.Score(class, item) uses the SoloPlay mercscore weights (DynamicTiers.js:8-60) on the Item stats available (defense .05, life 2, resists 1.625 mean, damage 3, base 1); unknown class errors; stats Item lacks (IAS, CB, OW, LL, FHR, Str, Dex, all skills, auras, per-element resists) are UNVERIFIED gaps needing types.go"
verified: U
evidence: "go test -short -p 1 ./internal/merc on the worker host equivalent (offline, TestScore two classes, TestScoreUnknownClass); tools/preflight-local.sh"
owns:
  - "internal/merc/gear.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G6, M11.
Align: replace the "U judgments" in `internal/merc/gear.go` with SoloLeveling's merc tier weights (`Item.autoEquipMerc`). The Amazon run's merc died 10 times (amazonboss2 finding 7).
Done when: data plus test on two merc types.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Merc items scored with SL merc weights, test on two merc types
<!-- AC:END -->
