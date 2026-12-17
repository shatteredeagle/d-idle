---
id: TASK-1260
title: 'dark-combat.deliveryUpkeep: dark-launch knob combat.deliveryUpkeep (ledger mirror)'
status: Dark
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - dark
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-combat.deliveryUpkeep"
mirror: darklaunch
knob:
  - "combat.deliveryUpkeep"
owns:
  - "data/darklaunch/combat.deliveryUpkeep.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/combat.deliveryUpkeep.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: dlv-upkeep-state (TASK-722). Why off: Built and tested offline only (simulator, two builds). The buff state ids now come from Skills.txt aurastate; no live or Proving Ground run has read them back for Paladin, Barbarian or Druid. Enable criteria: Mode 1 shadow on a sandbox night shows no disagreement beyond the state learning lines; scenario combat.buffs-stay-up green for Sorceress and Barbarian at mode 2; then 24 h watch with automatic revert on a hard breach Review by: 2026-12-11.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
