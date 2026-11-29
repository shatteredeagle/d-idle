---
id: TASK-1258
title: 'dark-bot.portalGuard: dark-launch knob bot.portalGuard (ledger mirror)'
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
card: "dark-bot.portalGuard"
mirror: darklaunch
knob:
  - "bot.portalGuard"
owns:
  - "data/darklaunch/bot.portalGuard.json"
exclusive: []
contracts: []
result: "ledger row default-on, synced from data/darklaunch by darkcards.py (not verified live)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.portalGuard.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: portalguard (42038a1c7). Why off: Until drill R3 (docs/fixportalmelee.md). Enable criteria: Drill R3 green Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
