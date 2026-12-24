---
id: TASK-75753
title: 'mercjudge: leveler judge passes the merc score fields through'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T18:47:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75752
priority: medium
ordinal: 69366000
card: "mercjudge"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-24)"
branch: agent/mercjudge
lane: next
verify: live
verified: U
owns:
  - "internal/leveler/judge.go"
  - "internal/leveler/judge_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "blocked, not started: itemreq.Item (hero lane) carries no stats and judgeMerc does not call merc.Score; needs the hero cards mercstatreq TASK-75757 and core TASK-75756 (not on main when this was written, so no dependency link yet)"
result: "not started: card only, rebased on main with mercfill (TASK-75752, d2dmerc.FillScore) and slmercparity present. mercjudge stays inert until a stats field reaches itemreq.Item (TASK-75757); nothing is verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24, second half of the merc score wiring (hero half: card mercfill, TASK-75752). judge.go:75 builds merc.Item from the base only (name, code, kind, req); itemreq.Item has only Code, Identified, Broken, so the stats must reach it (itemreq is hero lane: if a field there is needed, STOP and report it as a linked hero card). Dependency link TASK-75752 is added by the coordinator once mercfill is on main (the checker refuses a link to a task not on this branch). Depends on slmercparity (agent/slmercparity) and mercfill on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 judgeMerc passes the item's new merc.Item score fields (from the itemreq.Item or snapshot stats mercfill makes available) into merc.Item so merc.Score reads them; zero for an item without stats
- [ ] #2 Test with two merc classes; a candidate with IAS or a Conviction aura outscores a plain base
- [ ] #3 The card result says what is verified live and what is not
<!-- AC:END -->
