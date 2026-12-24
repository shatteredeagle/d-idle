---
id: TASK-75757
title: 'mercstatreq: itemreq.Item carries the stats the merc score needs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T19:11:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69368000
card: "mercstatreq"
no_milestone: "SoloLeveling alignment follow-up of mercfill (TASK-75752)"
branch: agent/mercstatcards
lane: next
verified: U
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
owns:
  - "internal/itemreq/itemreq.go"
  - "internal/itemreq/itemreq_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the bot lane's mercjudge pass-through (internal/leveler/judge.go) builds merc.Item from itemreq.Item, which has only Code/Identified/Broken. Done when the stats can ride along. Needs mercfill (d2dmerc.FillScore) and the stat source card mercstatsrc for real values.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 itemreq.Item gains the stat fields the merc score reads (same set as merc.Item fill, ids V per mercfill), zero values change nothing
- [ ] #2 tests on two builds; existing itemreq tests unchanged
<!-- AC:END -->
