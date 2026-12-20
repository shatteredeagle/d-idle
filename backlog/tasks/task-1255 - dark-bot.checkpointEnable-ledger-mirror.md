---
id: TASK-1255
title: 'dark-bot.checkpointEnable: dark-launch knob bot.checkpointEnable (ledger mirror)'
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
card: "dark-bot.checkpointEnable"
mirror: darklaunch
knob:
  - "bot.checkpointEnable"
owns:
  - "data/darklaunch/bot.checkpointEnable.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row bot.checkpointEnable is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-17 is past; enabled rows do not fail the ledger check (only dark and trial do), but the date is stale. Recommendation (coordinator, owner of the row): extend until the live drill (portal cast, retreat at low life, return after death) runs in an earned window, or retire."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.checkpointEnable.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: checkpoint1 (4c80a8b75). Why off: Checkpoint portal at danger areas: UNVERIFIED live. Card ckptlive runs the live drill. Enable criteria: Live drill green (portal cast healthy, retreat at low life, return after death); scenario/drill green, then flip on the sandboxes with a 24 h invariant-monitor watch and automatic revert on a hard breach Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
