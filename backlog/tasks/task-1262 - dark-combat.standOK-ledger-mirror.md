---
id: TASK-1262
title: 'dark-combat.standOK: dark-launch knob combat.standOK (ledger mirror)'
status: Dark
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
milestone: m-13
dependencies: []
priority: medium
card: "dark-combat.standOK"
mirror: darklaunch
knob:
  - "combat.standOK"
owns:
  - "data/darklaunch/combat.standOK.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row combat.standOK is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-26 (extended 2026-12-18 by the owner: waits for the earned runs). Next: the standing-Fallen drill, then graduate or extend before 2026-12-26."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/combat.standOK.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: botthreat (6f20628c2). Why off: S, off until a live drill. Enable criteria: Live drill with a standing Fallen Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
