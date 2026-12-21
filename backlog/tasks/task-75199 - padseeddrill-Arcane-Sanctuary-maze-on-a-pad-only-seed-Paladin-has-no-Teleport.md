---
id: TASK-75199
title: 'padseeddrill: Arcane Sanctuary maze on a pad-only seed (Paladin has no Teleport)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-20T23:02:00Z'
labels:
  - bot
  - drill
  - lane-bot
milestone: m-14
dependencies: []
priority: low
ordinal: 69113000
card: "padseeddrill"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/nav -run PadSeed; live: 'pad hop' line and the journal step done on a pad-only seed"
verify: live
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/nav/padseed_test.go"
  - "tools/provingground/scenarios/stepexec-act2chunks.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/paladin-act2-code-2026-12-20.md (The Arcane Sanctuary question, card padseed-drill, decomp66). Pick the 5 of 40 seeds where the teleport pads alone reach the journal, capture level 74 objects with the existing grid capture, assert the pad hop fires and the Paladin reaches the journal. Row marked mechanics only (CHEATED setup if any); the scenario file is commons: if the lane check puts it outside the nav lane, split it into a linked card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Offline: fixture of the captured level 74 grid and a nav test that the pad hop fires and the journal is reached
- [ ] #2 Scenario row added with expect_label Unverified and an honest 'mechanics only' note
- [ ] #3 LIVE (U, marked): one lab run on a pad-only seed reaches the journal; labelled mechanics only
<!-- AC:END -->
