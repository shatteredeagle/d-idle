---
id: TASK-75757
title: 'mercstatreq: itemreq.Item carries the stats the merc score needs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T19:11:00Z'
updated_date: '2026-12-24T23:37:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69368000
card: "mercstatreq"
no_milestone: "SoloLeveling alignment follow-up of mercfill (TASK-75752)"
branch: agent/mercstatreq
lane: next
verified: U
result: "merged, not verified live: itemreq.Item gains Stats []itemreq.Stat (own type, same fields as d2dmerc.Stat, since d2dmerc imports itemreq); inert until mercstatsrc fills it and mercjudge reads it"
evidence: "go vet + go test -p 1 ./internal/itemreq ./internal/invdesk ./internal/leveler; go vet ./internal/bot ./cmd/d2bot"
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
- [x] #1 itemreq.Item gains the stat fields the merc score reads (same set as merc.Item fill, ids V per mercfill), zero values change nothing
- [x] #2 tests on two builds; existing itemreq tests unchanged
<!-- AC:END -->
