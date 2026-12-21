---
id: TASK-1600
title: 'dark-bot.savePointRiskPct: dark-launch knob bot.savePointRiskPct (ledger mirror)'
status: Deferred
assignee:
  - user
created_date: '2026-12-04T02:35:13Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
  - by-design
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
lane: waiting-owner
lane_note: "backlog cleanup 2026-12-20: ledger row bot.savePointRiskPct is by_design (owner-gated) and the mirror is now Deferred. Owner question (open since 2026-12-05, ledger note 'owner decision pending'): turn on the adaptive save point (bot.savePointCapMin and bot.savePointRiskPct, arm B of docs/adaptive-save.md) and the in-place d2d save verb (bot.savePointInPlace) after a measured arm, or keep today's fixed save interval with all three at 0? Code card TASK-1597 (adaptsave) is in Verify."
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
