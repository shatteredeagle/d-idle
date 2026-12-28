---
id: TASK-76077
title: 'darkcap2: owner decisions on overdue enabled dark rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T17:31:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69479000
card: "darkcap2"
serves: "infra"
no_milestone: "coordinator housekeeping batch"
branch: agent/darkcap2-1228
lane: next
verified: U
owns:
  - "data/darklaunch/combat.missileDodge.json"
  - "data/darklaunch/bot.arbiterControl.json"
  - "data/darklaunch/bot.arbiterFamilies.json"
  - "data/darklaunch/bot.checkpointEnable.json"
  - "data/darklaunch/items.advisor.json"
  - "data/darklaunch/quests.stepExec.json"
  - "data/darklaunch/combat.standOK.json"
  - "data/darklaunch/town.plan.json"
  - "backlog/tasks/task-76075*"
  - "backlog/tasks/task-76076*"
  - "data/darklaunch/combat.runsByAI.json"
  - "data/darklaunch/items.oneHand2h.json"
  - "data/darklaunch/town.beltStripClick.json"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
  - "docs/probes/darkcap-overdue-2026-12-28.md"
  - "backlog/tasks/task-76074*"
exclusive: []
contracts: []
result: 'merged, not verified live: ledger rows updated per owner decisions, two cards filed'
evidence: 'python3 -I tools/darklaunch/check.py ok; tools/preflight-local.sh'
updated_date: '2026-12-28 17:36'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decisions 2026-12-28 on the eight overdue enabled rows. Data and cards only. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ledger rows carry the owner decisions of 2026-12-28; check.py ok
- [x] #2 cards townplan2default and missiledodgeretire filed
<!-- AC:END -->
