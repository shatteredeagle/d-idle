---
id: TASK-1254
title: 'dark-bot.arbiterFamilies: dark-launch knob bot.arbiterFamilies (ledger mirror)'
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
card: "dark-bot.arbiterFamilies"
mirror: darklaunch
knob:
  - "bot.arbiterFamilies"
owns:
  - "data/darklaunch/bot.arbiterFamilies.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row bot.arbiterFamilies is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-17 is past; enabled rows do not fail the ledger check (only dark and trial do), but the date is stale. Recommendation (coordinator, owner of the row): decide together with bot.arbiterControl (TASK-1253); the mask default 3 is already the code default."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.arbiterFamilies.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: arbfam (#1377, #1387). Why off: Family mask of the arbiter control path (default 3: survive and player); takes effect only with bot.arbiterControl 1, which is dark. Flipped together with it as one bundle. Enable criteria: Accelerated soak green plus a 45 min live watch on one sandbox with automatic revert on a hard breach (docs/process/dark-launch.md, bundle flip) Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
