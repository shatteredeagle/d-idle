---
id: TASK-1252
title: 'dark-agency.autoAlloc: dark-launch knob agency.autoAlloc (ledger mirror)'
status: Done
assignee:
  - user
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
milestone: m-13
dependencies: []
priority: medium
card: "dark-agency.autoAlloc"
mirror: darklaunch
knob:
  - "agency.autoAlloc"
owns:
  - "data/darklaunch/agency.autoAlloc.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/agency.autoAlloc.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: autoalloc (095630714). Why off: Off: points banked for the player; build lock exists. Enable criteria: Owner go; build-lock drill green Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
