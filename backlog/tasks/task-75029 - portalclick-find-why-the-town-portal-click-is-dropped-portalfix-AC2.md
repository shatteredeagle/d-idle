---
id: TASK-75029
title: 'portalclick: find why the town portal click is dropped (portalfix AC2)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T06:10:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69002000
card: "portalclick"
branch: agent/portalclick
lane: next
verified: U
result: "merged, not verified live. Cause (U, strong): the hero is dead (PlrMode 0/17, not in busyPMode) when the click goes out, so it is dropped and all retries are too; fix gives up at once with errPlayerDead. Not a lockstep-time artefact of the retry."
evidence: "bot.log GK 6150 lines 145795-145802 (hero life 5, 7 Bone Mages adjacent, died at 145809); night cache: 51 first-try drops, 49 reach try 2 and 3 (no transient recovery), 35 of 49 followed by character died within 60 lines. go test ./cmd/d2bot (the worker host)."
live_check: "earned row with a Sorceress death near a portal click (GK/GL runs): success: bot.log shows give-up at once with errPlayerDead instead of repeated dropped clicks"
owns:
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/d2dwire_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 07:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From portalfix (TASK-75028) AC2, which lane-bot could not do: 44 of 230 Sorceress deaths (docs/probes/sorceress-deaths-2026-12-18.md) are portal clicks dropped after three tries. The click and retry are in cmd/d2bot/d2dwire.go (~447); the worker suspects the 3 tries within 0.1 s are lockstep time (UNVERIFIED). Find the cause from existing bot.log lines (GK 6150-6153), then fix with a pause or a retry on portal-open state, tested with the fake. cmd/d2drill/portal_copy.go is a copy in the lab lane: report, do not edit. Done when the test passes for two builds and an earned run shows no 'portal click dropped' lines (say verified live or not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cause of the dropped click found with bot.log references
- [x] #2 fix with test for two builds
<!-- AC:END -->
