---
id: TASK-75586
title: 'slandgate: drop quests.andarielGateLevel 11 (SoloLeveling has none)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T16:22:00Z'
updated_date: '2026-12-23T22:27:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 69307000
card: "slandgate"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slandgate
lane: next
result: "merged, not verified live: quests.andarielGateLevel defaults 0 (the data row, level none); config_hash 428b3543027c"
verified: U
owns:
  - "internal/env/tuning_quests.go"
  - "internal/plandata/actgates.json"
  - "docs/knobs.md"
  - "internal/bot/actgate_test.go"
  - "internal/bot/andykit_test.go"
  - "internal/bot/kitplan_test.go"
  - "release/gates.json"
evidence: "go test -short -p 1 internal/env internal/plandata internal/bot internal/scenario tools/knobdump (CI-equivalent env); TestActGateAndarielLevelKnob, TestActGateAndarielLevelDefaultIsNone, TestActGateMetLiftsTheMarginWall, TestBossKitIsShoppedFromSixteenAtTheDefaultGate on Paladin and Sorceress; go run ./cmd/effcfg --app --check"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S7, section 4 O12 (item M-gate).
Owner decision 2026-12-23 item 1 (sldecisions2): ALIGN, the level 11 board gate before Andariel goes; the game's own boss floor stays. Config card: goes alone.
Done when: `quests.andarielGateLevel` default 0, docs/knobs.md source updated, test on two builds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `quests.andarielGateLevel` default 0 with a test on two builds (Sorceress and one other)
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED: every stored arm (night-2026-12-24-AC/AD/AF, 40 effcfg.json) has quests.andarielGateLevel 0 with source scenario-row, so the new DEFAULT is never read; needed: an Earned arm on a pin containing 77ea593a5e whose effcfg shows source default (row without the override).
