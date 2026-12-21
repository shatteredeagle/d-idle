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
  - lane-ops
  - dark
  - by-design
milestone: m-13
dependencies: []
priority: low
card: "dark-town.identifyTome"
mirror: darklaunch
knob:
  - "town.identifyTome"
owns:
  - "data/darklaunch/town.identifyTome.json"
exclusive: []
contracts: []
lane: parked
lane_note: "backlog cleanup 2026-12-20: ledger row town.identifyTome is by_design: a permanent default the owner gates (no review date, owner decision 2026-12-16); nothing to graduate. Unfreeze: an owner decision changes the default. Optional player errand (owner 2026-11-28)."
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
