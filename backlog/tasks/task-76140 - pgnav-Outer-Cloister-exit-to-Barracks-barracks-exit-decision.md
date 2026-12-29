---
id: TASK-76140
title: 'pgnav: Outer Cloister exit to Barracks, barracks exit decision'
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
ordinal: 69507000
card: "pgnav"
serves: "evidence"
branch: agent/pgfollow
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/nav"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lab runs (docs/probes/pg-cain-board-nav-rows-2026-12-29.md, branch agent/pgrows c78774f8b3): nav.barracks-return RED 4/4: the bot leaves the Barracks by town (walk, hastp false) while the row asserts another exit; decide the intended exit and the Outer Cloister to Barracks exit. Done when the decision is written in the card result and the row can assert it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decide intended Barracks exit (town vs walk) and Outer Cloister to Barracks exit; record in result
- [ ] #2 State what nav.barracks-return should assert
<!-- AC:END -->
