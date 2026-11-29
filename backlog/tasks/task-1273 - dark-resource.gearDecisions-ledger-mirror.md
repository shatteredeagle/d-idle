---
id: TASK-1273
title: 'dark-resource.gearDecisions: dark-launch knob resource.gearDecisions (ledger mirror)'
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
card: "dark-resource.gearDecisions"
mirror: darklaunch
knob:
  - "resource.gearDecisions"
owns:
  - "data/darklaunch/resource.gearDecisions.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/resource.gearDecisions.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: gearplayer (ee900f837). Why off: Default 0 = the player decides equipment (user decision); 1 is legacy for measured runs. Enable criteria: Owner go only; stays 0 by design Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
