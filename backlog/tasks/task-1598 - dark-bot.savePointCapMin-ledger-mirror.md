---
id: TASK-1598
title: 'dark-bot.savePointCapMin: dark-launch knob bot.savePointCapMin (ledger mirror)'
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
card: "dark-bot.savePointCapMin"
mirror: darklaunch
knob:
  - "bot.savePointCapMin"
owns:
  - "data/darklaunch/bot.savePointCapMin.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/bot.savePointCapMin.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: adaptsave (branch agent/adaptsave). Why off: Adaptive spacing (design 2026-12-03): lengthens the save interval while little xp is at risk; changes crash-loss exposure, so it needs a measured arm first. Offline tests only. Enable criteria: Soak arm B of docs/research/adaptive-restart-design-2026-12-03.md section 4 with bot.savePointRiskPct: max xp at risk under 15 minutes of xp at the arm's own rate, restarts per hour down, writes after start 0. Review by: 2026-12-06.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
