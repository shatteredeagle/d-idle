---
id: TASK-1560
title: 'dark-boss.retreat: dark-launch knob boss.retreat (ledger mirror)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-03T05:47:01Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
  - by-design
milestone: m-13
dependencies: []
priority: medium
card: "dark-boss.retreat"
mirror: darklaunch
knob:
  - "boss.retreat"
owns:
  - "data/darklaunch/boss.retreat.json"
exclusive: []
contracts: []
lane: parked
lane_note: "backlog cleanup 2026-12-20: ledger row boss.retreat is by_design: a permanent default the owner gates (no review date, owner decision 2026-12-16); nothing to graduate. Unfreeze: an owner decision changes the default. Lab lever; the Paladin Andariel row runs the staged retreat from data (owner 2026-12-03)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/boss.retreat.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: arenarun (bossadapter 73dabd409). Why off: The staged retreat (staging portal, retreat trips, the row's own chicken line) was never run live; the Boss Testing Ground compares it on and off before the default changes. Enable criteria: arena sweep kill rate with retreat on >= off and no safety cancels while staged Review by: 2026-12-06.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
