---
id: TASK-75588
title: 'gsdefault: leveler.gearScore on by default for bot-decided gear (M2)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:23:00Z'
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
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/env/tuning_leveler.go"
  - "internal/leveler/gearscore.go"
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
- [ ] #1 gearScore default 1 for bot-decided gear, player lock unchanged
- [ ] #2 Two-class equip test (Amazon bow, Paladin armour)
<!-- AC:END -->
