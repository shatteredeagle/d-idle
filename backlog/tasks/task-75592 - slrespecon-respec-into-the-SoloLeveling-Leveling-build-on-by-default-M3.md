---
id: TASK-75592
title: 'slrespecon: respec into the SoloLeveling Leveling build on by default (M3)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:25:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75591
priority: high
ordinal: 69313000
card: "slrespecon"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slrespecon
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/plandata/build-sololeveling_amazon_start.json"
  - "internal/plandata/build-sololeveling_assassin_start.json"
  - "internal/plandata/build-sololeveling_barbarian_start.json"
  - "internal/plandata/build-sololeveling_druid_start.json"
  - "internal/plandata/build-sololeveling_necromancer_start.json"
  - "internal/plandata/build-sololeveling_paladin_start.json"
  - "internal/plandata/build-sololeveling_sorceress_start.json"
  - "internal/env/tuning_respec.go"
  - "internal/bot/respecset.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.1 B3, M3.
Owner decision 2026-12-23 item 3: respec into the SoloLeveling Leveling build at `respecOne`, per class, only AFTER the earned replication of that class (slrespecrepl). `respec.enabled true` in the seven Start tables, `respec.driver` on, `>=` test (not `==`, audit O4), Den guard. Config card: goes alone.
Done when: enabled per class with its replication cited, two-class test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Enabled only for classes with a passed replication
- [ ] #2 `>=` trigger and Den guard tested on two classes
<!-- AC:END -->
