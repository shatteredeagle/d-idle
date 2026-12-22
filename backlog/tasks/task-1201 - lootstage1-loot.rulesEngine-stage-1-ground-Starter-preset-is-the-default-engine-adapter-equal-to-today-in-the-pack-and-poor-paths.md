---
id: TASK-1201
title: >-
  lootstage1: loot.rulesEngine stage 1 (ground, Starter preset) is the default,
  engine adapter equal to today in the pack and poor paths
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:22:00Z'
updated_date: '2026-11-29T04:49:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 567000
card: "lootstage1"
lane: next
ship: on
evidence: "TestEnginePickUpEqualsTodayInThePackAndPoorPaths (18 PickUp outcomes, Sorceress and Amazon, real tables: 14 differed before the adapter fix, 0 after), the six merge-gate failures of agent/lootquests green, TestEngineGroundStageEqualsToday 6720 decisions 0 differ"
result: "Default stage 1 (ground); stages 2 and 3 behind the knob; ledger row re-scoped to stage 2 (dark, review_by 2026-12-12). Four adapter or preset differences fixed: a pickup sell rule mapped to Keep instead of Sell (lost the sell room margin and the per-cell bypass), the quest invariant had no tier (filtered), the Starter poor rule used gold lt 300 instead of the looter poor line (recovery raises it), a label-only unit hid a read identified flag. Build-specific: none (poor line is the loot.poorGoldBelow knob, rules are the Starter data). Proof is sim with real tables, two classes; not verified live."
owns:
  - "internal/env/tuning_loot.go"
  - "internal/loot/"
  - "internal/lootrules/"
  - "data/darklaunch/loot.rulesEngine.json"
  - "docs/lootrules.md"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "loot.rulesEngine"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Replaces agent/lootquests task-1198, which failed go-whole: stage 1 was not behaviour-equal to the pickit in the full-pack, quest-item and poor/recovery paths. Done when the six tests pass at default stage 1 and an outcome-level equality test covers those paths.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 adapter: a sell rule with pickup is a Sell verdict that skips the per-cell bar (Verdict.Take), the quest floor is tier S, a label's set identified flag is read
- [x] #2 poor line: Starter g-poor-gear uses the need poor (loot.poorGoldBelow, kit gold while recovering) instead of a gold literal
- [x] #3 PickUp equality test for full pack, quest item, poor, recovery and last cells, two classes
- [x] #4 default stage 1; ledger row re-scoped to stage 2 (status dark, review_by 2026-12-12)
<!-- AC:END -->
