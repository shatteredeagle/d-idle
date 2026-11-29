---
id: TASK-1263
title: 'dark-combat.threatDodge: dark-launch knob combat.threatDodge (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
milestone: m-13
dependencies: []
priority: medium
card: "dark-combat.threatDodge"
mirror: darklaunch
knob:
  - "combat.threatDodge"
owns:
  - "data/darklaunch/combat.threatDodge.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/combat.threatDodge.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: botthreat (6f20628c2). Why off: Off until a live drill. Enable criteria: Live drill green; then scenario/drill green, then flip on the sandboxes with a 24 h invariant-monitor watch and automatic revert on a hard breach Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
