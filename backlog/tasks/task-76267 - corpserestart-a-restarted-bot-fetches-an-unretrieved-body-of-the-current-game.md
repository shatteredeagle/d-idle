---
id: TASK-76267
title: 'corpserestart: a restarted bot fetches an unretrieved body of the current game'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T04:41:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 69556000
card: "corpserestart"
serves: "player:the hero fetches its body after a bot restart"
no_milestone: "restart and crash recovery, lower priority than startdead (coordinator 2026-12-31)"
branch: agent/startdead
lane: later
verified: U
owns:
  - "internal/bot/death.go"
result: "not started: card only, lower priority; starts after the lab run of corpsebody2 + startdead; not verified live"
partial: true
partial_reason: "card only: the worker starts after the lab run of corpsebody2 and startdead"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the corpsebody Sor12 run 2026-12-31: the only reader of a pre-existing deaths.json record at start is savepoint.go corpseOutstanding; retrieval runs only inside the bot's own death handling. A restart or crash with a body on the ground abandons it today. Start the worker only after the lab run of corpsebody2 + startdead, unless that shows the bot cannot start dead.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 on start an unretrieved deaths.json record of the current game (age <= 2 h, value >= bot.corpseValueMin, survivable area) is fetched through the existing retrieval path after the normal chores
- [ ] #2 seeded or staged records do not count toward the death-spiral guard; tested on two builds
<!-- AC:END -->
