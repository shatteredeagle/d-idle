---
id: TASK-1257
title: 'dark-bot.farmReset: dark-launch knob bot.farmReset (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
milestone: m-13
dependencies: []
priority: medium
card: "dark-bot.farmReset"
mirror: darklaunch
knob:
  - "bot.farmReset"
owns:
  - "data/darklaunch/bot.farmReset.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.farmReset.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: farmloop (56c98f8ba). Why off: WIP knobs; not verified. Enable criteria: levelsim -farmreset beats baseline XP/min; sandbox day Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
