---
id: TASK-75089
title: 'slecontoolsdrop: remove tools_of_the_trade from the recert rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T20:55:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-22
dependencies: []
priority: medium
ordinal: 69028000
card: "slecontoolsdrop"
branch: agent/slecontoolsdrop
lane: next
verified: U
epic: "epic-slecon"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/slecon-reconcile-2026-12-18.md (card sleconrec, branch agent/sleconrec). Row 7: Tools of the Trade is still in tap_quest of the recert rows; the audit verdict is DROP. Remove tools_of_the_trade from tap_quest of the two recert rows only (level.fresh-andariel-b-recert and level.fresh-andariel-sorc-b-recert), regenerate the tools/provingground/ golden files, recert pass rule unchanged. Say in the result that the arm changed after seed registration, so old and new arms are not mixed in one G1 count (do this between arms, not under a running arm: lane-lab tells when). Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tap removed from the two recert rows, goldens regenerated
<!-- AC:END -->
