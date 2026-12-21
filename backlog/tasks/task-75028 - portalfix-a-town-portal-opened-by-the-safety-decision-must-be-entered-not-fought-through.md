---
id: TASK-75028
title: 'portalfix: a town portal opened by the safety decision must be entered, not fought through'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T06:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69001000
card: "portalfix"
branch: agent/portalfix
lane: now
verified: U
result: "merged, not verified live. AC1: portalOpened() maps an unmapped combat.ErrTownPortal to the emergency town trip (0bab669388). AC2 was taken by portalclick (TASK-75029, Verify): the dropped click came from a dead hero, the retry gives up with errPlayerDead. Backlog cleanup 2026-12-20 moved the card to Verify."
evidence: "go test -p 1 -run PortalOpened|TravelPortal|DoStarts ./internal/bot (Sorceress and Paladin)"
live_check: "next earned Sorceress lab run on the Monastery and Catacombs cell: count deaths that follow a 'safety decision town-portal' line with no town entry, against 98 of 230 in docs/probes/sorceress-deaths-2026-12-18.md (TASK-75026); success: that share falls clearly, writes after start 0"
owns:
  - "internal/combat/"
  - "internal/bot/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence: docs/probes/sorceress-deaths-2026-12-18.md (branch agent/sordeath, TASK-75026): of 230 Sorceress deaths on PIN-G/K/L, 98 (43%) happened after a town portal was opened and not entered: the nav leg returns an unmapped combat.ErrTownPortal, the loop logs 'action failed' and failFight starts a sweep (example GK-6150 bot.log around 2026-12-17T23:54:34, area 33, life 19 of 115, 'safety decision town-portal'). Another 44 (19%) are portal clicks dropped after three tries. Fix: map the portal error so the bot enters the portal it opened (and retries the click with a pause); test with fake memory for two builds (Sorceress and Paladin). Done when the test shows entering the portal after the safety decision and a lab run shows the death share falling (say verified live or not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 portal error handled: bot enters the opened portal; test for two builds
- [x] #2 dropped portal click retried with pause; test (done by portalclick TASK-75029)
<!-- AC:END -->
