---
id: TASK-75588
title: 'gsdefault: leveler.gearScore on by default for bot-decided gear (M2)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:23:00Z'
updated_date: '2026-12-24T00:31:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75478
priority: high
ordinal: 69309000
card: "gsdefault"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/gsdefault
lane: next
result: "merged, not verified live: leveler.gearScore defaults 1 (bot-decided gear only); human lock unchanged (resource.gearDecisions 0, earned auto_equip unlock now carries only resource.gearDecisions). config_hash app 428b3543027c -> 3bfa54b6a527, lab bb56dbbe9593 -> 60d8df55b6a4"
evidence: "go test -short ./internal/leveler ./internal/effcfg ./internal/env ./tools/knobdump; TestGearScoreKnobDefaultOn, TestGearScoreDefaultEquipsBowAndArmor (Amazon sbw, Paladin chn); go run ./cmd/effcfg --app/--lab"
verified: U
owns:
  - "internal/env/tuning_leveler.go"
  - "internal/leveler/gearscore.go"
  - "internal/leveler/gearscore_test.go"
  - "internal/leveler/equip_sim_test.go"
  - "internal/leveler/broken_test.go"
  - "data/unlocks/automations.json"
  - "release/features.json"
  - "docs/automation-unlocks.md"
  - "docs/knobs.md"
  - "release/gates.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/apppreset.json"
  - "internal/automation/automation_test.go"
  - "cmd/d2bot/automation_test.go"
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "internal/scenario/predict.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G1/G2, M2.
Owner decision 2026-12-23 item 2 (sldecisions2): ADR 0004 is lifted for BOT-decided gear only. `leveler.gearScore` defaults to 1 for the bot; the player lock (earned auto_equip unlock, `resource.gearDecisions` 0 for human players) stays. Config card: goes alone.
Done when: knob default 1 for the bot path, human-player path still locked, two-class equip test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gearScore default 1 for bot-decided gear, player lock unchanged
- [x] #2 Two-class equip test (Amazon bow, Paladin armour)
<!-- AC:END -->
