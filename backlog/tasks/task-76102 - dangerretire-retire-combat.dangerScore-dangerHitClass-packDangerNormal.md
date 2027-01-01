---
id: TASK-76102
title: 'dangerretire: retire combat.dangerScore, dangerHitClass, packDangerNormal'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T20:25:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
lane_note: "merges ALONE (config_hash moves once), after townplan2default, escapeor and lane-bot retirement card; order is by queueing, not by card dependency"
priority: medium
ordinal: 69490000
card: "dangerretire"
serves: "infra"
no_milestone: "dark ledger audit 2026-12-28 retirement"
branch: agent/dangerretire
lane: next
ship: on
result: "combat.dangerScore, dangerHitClass, packDangerNormal retired (all default 0): danger-score safety rule, family hit table and Normal affix rows deleted, plus the orphaned dangerDrinkAt, dangerLeaveAt, dangerDrinkMaxPct; behaviour equals defaults; merged, not verified live"
evidence: go vet and go test -p 1 ./internal/combat ./internal/env green; go vet ./internal/bot ./cmd/d2bot clean; cfgpin ok e016c86ffeea
verified: U
owns:
  - "data/darklaunch/combat.dangerHitClass.json"
  - "data/darklaunch/combat.dangerScore.json"
  - "data/darklaunch/combat.packDangerNormal.json"
  - "data/seeds/heldout.d/dangerscore.json"
  - "data/seeds/heldout.d/decomparms.json"
  - "docs/knobs.md"
  - "internal/combat/affix.go"
  - "internal/combat/danger.go"
  - "internal/combat/dangerhit.go"
  - "internal/combat/dangerhit.json"
  - "internal/combat/dangerhit_test.go"
  - "internal/combat/dangerwire.go"
  - "internal/combat/dangerwire_test.go"
  - "internal/combat/decisionlog.go"
  - "internal/combat/decisionlog_test.go"
  - "internal/combat/drinklog.go"
  - "internal/combat/fighter.go"
  - "internal/combat/hard.go"
  - "internal/combat/hard_test.go"
  - "internal/combat/portalgate_test.go"
  - "internal/combat/safety.go"
  - "internal/combat/softleave_test.go"
  - "internal/env/retired_combat_dangerDrinkAt.go"
  - "internal/env/retired_combat_dangerDrinkMaxPct.go"
  - "internal/env/retired_combat_dangerHitClass.go"
  - "internal/env/retired_combat_dangerLeaveAt.go"
  - "internal/env/retired_combat_dangerScore.go"
  - "internal/env/retired_combat_packDangerNormal.go"
  - "internal/env/tuning_combat.go"
  - "release/gates.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
knob:
  - "combat.dangerScore"
  - "combat.dangerHitClass"
  - "combat.packDangerNormal"
updated_date: '2026-12-28 21:54'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-28 (dark ledger audit): three default-0 knobs retired in one card, merged alone. Done when: code reads gone, keys retired, ledger rows retired, six paired arm rows removed, knobs.md and config_hash regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 code reads of the three knobs deleted, behaviour equals the old defaults
- [x] #2 keys retired, ledger rows retired, arms and scenarios removed, knobs.md and config_hash regenerated
<!-- AC:END -->
