---
id: TASK-75028
title: 'portalfix: a town portal opened by the safety decision must be entered, not fought through'
status: Proposed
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
partial: true
partial_reason: "AC2 click retry is in cmd/d2bot/d2dwire.go, outside owns; patch in the report"
result: "merged, not verified live. AC1 done: portalOpened() maps an unmapped combat.ErrTownPortal (nav fight on a travel walk) to the emergency town trip in r.do, task tag and boss end. AC2 NOT done: the click retry lives in cmd/d2bot/d2dwire.go (outside owns); it already pauses 300 ms on the game clock between tries, patch in the report."
evidence: "go test -p 1 -run PortalOpened|TravelPortal|DoStarts ./internal/bot (Sorceress and Paladin)"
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
- [ ] #2 dropped portal click retried with pause; test
<!-- AC:END -->
