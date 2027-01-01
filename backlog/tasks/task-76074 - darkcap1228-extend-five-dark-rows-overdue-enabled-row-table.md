---
id: TASK-76074
title: 'darkcap1228: extend five dark rows, overdue enabled-row table'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T17:23:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69476000
card: "darkcap1228"
serves: "infra"
no_milestone: "coordinator housekeeping batch"
branch: agent/darkcap1228
lane: next
verified: U
owns:
  - "data/darklaunch/combat.runsByAI.json"
  - "data/darklaunch/items.oneHand2h.json"
  - "data/darklaunch/town.beltStripClick.json"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
  - "docs/probes/darkcap-overdue-2026-12-28.md"
exclusive: []
contracts: []
result: 'merged, not verified live: five dark rows extended (three to 2027-01-04 with reviewed_on, two to 2027-01-13), overdue table written, no status changed'
evidence: 'python3 -I tools/darklaunch/check.py --today 2026-12-28 ok; tools/preflight-local.sh'
updated_date: '2026-12-28 17:23'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-28. Done when both are merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 five dark rows extended, check.py ok
- [x] #2 overdue enabled-row table written, no status changed
<!-- AC:END -->
