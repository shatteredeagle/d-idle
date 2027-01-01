---
id: TASK-76291
title: 'pendingscen: four pending Proving Ground scenarios cannot run (board.hold.timeout, board.hold.too-weak, board.park-retry-after-release, town.repair-trip): make them runnable'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T18:23:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: low
ordinal: 69563000
card: "pendingscen"
serves: "evidence"
no_milestone: "lab tooling, low priority"
branch: agent/lab-cards-2027-01-03
lane: next
verified: U
result: "not started: card only (verified live: not applicable)"
partial: true
partial_reason: "scenario card filed by the lab lane; a worker does it"
owns:
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/scenarios/behaviours.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Class-A batch on main 7d9407d0eb: these four report PENDING 1 (status pending in the scenario file, pending_reason says why). Find each pending_reason in tools/provingground/scenarios (grep the ids), fix what blocks them, run them. Files may differ: widen owns as the reasons require.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The four scenarios run (status not pending) and give GREEN or a real RED on main
<!-- AC:END -->
