---
id: TASK-75154
title: 'drvspike: log which goroutines send game exchanges off the stepping goroutine (T6 stretch pairs)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-19T20:20:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69076000
card: "drvspike"
branch: agent/drvspike
lane: next
verified: U
controls: TODO
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/client_test.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "docs/probes/drvspike.md"
exclusive: []
contracts: []
updated_date: '2026-12-20 04:31'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/driver-protocol-2026-12-19.md section 5 (drvproto, Opus). Sizing spike (4 h) for making the bot tick-synchronous: 5 to 7 off-loop goroutines touch the game (questboard hand-in and choice, invdesk, feats, pact, cheat gate). Start after dxstepper merges (pacer.go). Headless d2d on the lab at nice 19, at most 2 at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a log-only env switch that logs any exchange made from a goroutine other than the stepping one, with verb, tick and stack; off by default; test
- [ ] #2 plain and one-core stretched T6 pairs run with it (as sctail ran them); docs/probes/drvspike.md has a table of off-owner call sites with counts
- [ ] #3 the record says whether divergence record 169580 (extra debug itemat, one-core run) is one of them
<!-- AC:END -->
