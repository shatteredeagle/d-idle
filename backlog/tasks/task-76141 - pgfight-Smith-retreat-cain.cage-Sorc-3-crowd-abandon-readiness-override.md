---
id: TASK-76141
title: 'pgfight: Smith retreat, cain.cage Sorc/3 crowd-abandon, readiness override'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T14:01:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69508000
card: "pgfight"
serves: "evidence"
branch: agent/pgfollow
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/bot"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lab runs (agent/pgact1 adea308f9b docs/probes/pg-act1more-rows-2026-12-29.md; agent/pgrows c78774f8b3): (1) act1.tools.malus Pala/11: Smith fight abandoned 3 times with merc dead, chunk parked. (2) cain.cage Sorc/3 RED: crowd-abandon at arrival while free_cain is queued. (3) act1.andariel.slaughter Pala/11: act gate override 'risky' sent a 4-potion hero to Catacombs 4 and it died twice: is the override intended? Done when each has a decision or fix card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decide Smith retreat with merc dead
- [ ] #2 Decide cain.cage Sorc/3 crowd-abandon vs queued free_cain
- [ ] #3 Decide whether the risky readiness override at 4 potions is intended
<!-- AC:END -->
