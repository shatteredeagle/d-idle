---
id: TASK-75394
title: 'skpevidence: give the 21 skp-* proof cards a real evidence line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T17:37:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69231000
card: "skpevidence"
no_milestone: "follow-up of planmerged (TASK-75361) AC2; Fable gap closure tracker TASK-75278"
branch: agent/skpevidence
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
planmerged AC2: prefilled skp-* evidence lines read as results. Clearing them fails check.py (ship on needs evidence). Decide per card: real evidence or ship dark; coordinator order: do not relax the rule, do not bulk-ship dark. Found by planmerged on 2026-12-22.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Each skp-* card with ship on has an evidence: line naming a real command, log or run, or the card ships dark; check.py clean
<!-- AC:END -->
