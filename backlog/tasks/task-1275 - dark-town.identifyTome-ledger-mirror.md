---
id: TASK-1275
title: 'dark-town.identifyTome: dark-launch knob town.identifyTome (ledger mirror)'
status: Deferred
assignee:
  - user
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - dark
  - by-design
milestone: m-13
dependencies: []
priority: medium
card: "dark-town.identifyTome"
mirror: darklaunch
knob:
  - "town.identifyTome"
owns:
  - "data/darklaunch/town.identifyTome.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/town.identifyTome.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: idtome (bb2634cc9). Why off: Optional player errand: may the bot buy identify scrolls/tomes (permanent option, owner decision 2026-11-28). Enable criteria: None: permanent player option Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
