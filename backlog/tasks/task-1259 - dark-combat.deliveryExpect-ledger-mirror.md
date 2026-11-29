---
id: TASK-1259
title: 'dark-combat.deliveryExpect: dark-launch knob combat.deliveryExpect (ledger mirror)'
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
card: "dark-combat.deliveryExpect"
mirror: darklaunch
knob:
  - "combat.deliveryExpect"
owns:
  - "data/darklaunch/combat.deliveryExpect.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/combat.deliveryExpect.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: dlv-expect (b91908a8b). Why off: Mode 1 records only; 2 skips failing skills. Enable criteria: Mode 1 failure log reviewed; then scenario/drill green, then flip on the sandboxes with a 24 h invariant-monitor watch and automatic revert on a hard breach Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
