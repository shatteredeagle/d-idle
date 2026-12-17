---
id: TASK-1600
title: 'dark-bot.savePointRiskPct: dark-launch knob bot.savePointRiskPct (ledger mirror)'
status: Dark
assignee:
  - user
created_date: '2026-12-04T02:35:13Z'
labels:
  - bot
  - feature
  - dark
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-bot.savePointRiskPct"
mirror: darklaunch
knob:
  - "bot.savePointRiskPct"
owns:
  - "data/darklaunch/bot.savePointRiskPct.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.savePointRiskPct.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: adaptsave (branch agent/adaptsave). Why off: Same as bot.savePointCapMin (the pair works together; either 0 keeps today's behaviour). Enable criteria: Same arm as bot.savePointCapMin. Review by: 2026-12-06.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
