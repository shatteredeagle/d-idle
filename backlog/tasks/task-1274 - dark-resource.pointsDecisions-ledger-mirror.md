---
id: TASK-1274
title: 'dark-resource.pointsDecisions: dark-launch knob resource.pointsDecisions (ledger mirror)'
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
card: "dark-resource.pointsDecisions"
mirror: darklaunch
knob:
  - "resource.pointsDecisions"
owns:
  - "data/darklaunch/resource.pointsDecisions.json"
exclusive: []
contracts: []
lane: parked
lane_note: "backlog cleanup 2026-12-20: ledger row resource.pointsDecisions is by_design: a permanent default the owner gates (no review date, owner decision 2026-12-16); nothing to graduate. Unfreeze: an owner decision changes the default. Default 0, the player decides."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/resource.pointsDecisions.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: agencyp0 (812d9de60). Why off: Default 0 = the player decides (user decision); 1 is legacy for drills and soaks. Enable criteria: Owner go only (product decision, not a defect); stays 0 by design Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
