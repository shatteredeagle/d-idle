---
id: TASK-1264
title: 'dark-items.advisor: dark-launch knob items.advisor (ledger mirror)'
status: Dark
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - dark
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-items.advisor"
mirror: darklaunch
knob:
  - "items.advisor"
owns:
  - "data/darklaunch/items.advisor.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/items.advisor.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: advisor1 (TASK-991, branch agent/advisor1). Why off: Advice section built (internal/advisor, watch.AdviceSection) but the bot does not yet gather the stock and pass FunConfig.Advice; the lines are unreviewed by the d2-sme agent. Enable criteria: d2-sme reviews the advice lines for each class on a real stock; the bot-side stock gatherer is wired; advice stays lines only (no item moves) without an owner go. Review by: 2026-12-11.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
