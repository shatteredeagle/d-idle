---
id: TASK-1261
title: 'dark-combat.missileDodge: dark-launch knob combat.missileDodge (ledger mirror)'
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
card: "dark-combat.missileDodge"
mirror: darklaunch
knob:
  - "combat.missileDodge"
owns:
  - "data/darklaunch/combat.missileDodge.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row combat.missileDodge is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-17 is past; enabled rows do not fail the ledger check (only dark and trial do), but the date is stale. Recommendation (coordinator, owner of the row): enabled since 2026-10-30 with no live drill on record (U); run the dodge drill (fire wall, lightning, hydra) or retire."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/combat.missileDodge.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: initial snapshot (b030e4fbf). Why off: Unverified live. Enable criteria: Live drill: dodge succeeds vs fire wall, lightning, hydra; no flail Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
