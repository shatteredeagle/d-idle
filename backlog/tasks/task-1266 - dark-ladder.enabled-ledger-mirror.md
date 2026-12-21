---
id: TASK-1266
title: 'dark-ladder.enabled: dark-launch knob ladder.enabled (ledger mirror)'
status: Deferred
assignee:
  - credit-runner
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
card: "dark-ladder.enabled"
mirror: darklaunch
knob:
  - "ladder.enabled"
owns:
  - "data/darklaunch/ladder.enabled.json"
exclusive: []
contracts: []
lane: parked
lane_note: "backlog cleanup 2026-12-20: ledger row ladder.enabled is by_design: a permanent default the owner gates (no review date, owner decision 2026-12-16); nothing to graduate. Unfreeze: an owner decision changes the default. Mode switch: on in d2bot play -ladder, off in gate and soak runs."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/ladder.enabled.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: ladder (dce8867d9). Why off: Mode switch: on in `d2bot play -ladder`, off in gate and soak runs (cmd/d2bot/ladder.go); not a dark launch. Enable criteria: None: permanent mode switch Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
