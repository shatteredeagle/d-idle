---
id: TASK-2253
title: 'townloopguard: No-progress watchdog for town loops and attack-step errors'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2253000
card: "townloopguard"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/townloopguard-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the town-loop rule is built: stage2 commit fca2e262ce 'bot.townLoopTrips town loop guard (townloopguard)' (internal/bot/townloop.go, docs/knobs.md bot.townLoopTrips 3), plus the town stall watchdog bot.townStallMin (20119014c5) and the stall ladder (internal/bot/stall_test.go). No research doc and no measurement were written. Closed by bclean-todo1 2026-12-20."
evidence: "git show fca2e262ce; internal/bot/townloop.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Kolbot-SoloPlay issues #86 (town loop), #66 (stall after an attack error), #72 and #94 (paused main script never resumed). Done when: the measurement below is run and written up.

Rule: two town round trips with no kill, pickup, area change or quest step end the loop (log a line, skip the cause for this run); an error in the attack step ends in a town return, not a stall; a pause set by an event is always cleared.

No-regression check: Fake run whose merc check keeps failing: the run leaves the loop within N trips; fake attack error: town return within one tick; existing soaks show no new town trips.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: the town-loop rule is built: stage2 commit fca2e262ce 'bot.townLoopTrips town loop guard (townloopguard)' (internal/bot/townloop.go, docs/knobs.md bot.townLoopTrips 3), plus the town stall watchdog bot.townStallMin (20119014c5) ...)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: the town-loop rule is built: stage2 commit fca2e262ce 'bot.townLoopTrips town loop guard (townloopguard)' (internal/bot/townloop.go, docs/knobs.md bot.townLoopTrips 3), plus the town stall watchdog bot.townStallMin (20119014c5) ...)
<!-- AC:END -->
