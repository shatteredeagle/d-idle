---
id: TASK-75154
title: 'drvspike: log which goroutines send game exchanges off the stepping goroutine (T6 stretch pairs)'
status: Proposed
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
result: "Owner check D2DCTL_OWNER_LOG added (log-only, off by default, tests). 8 valid T6 runs (seed 23, 60,000 ticks, autoloot on; plain and one core): the only off-owner exchanges are save and quit at the run end (2 per run of about 383,000); 263 guard Watch registrations per run come from a goroutine. Record 169580 is not an off-owner exchange; its shape recurred in 2 of 5 one-core runs and is the guard registration race (S). Headless d2d only, not verified in the live game; estimate in docs/probes/drvspike.md section 5."
evidence: "docs/probes/drvspike.md; go test -p 1 ./internal/d2dctl ./internal/d2dinput; d2ddet compare on ds-*, dt-*, du-* journals in the worker-host run dir det-drvspike"
controls: TODO
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/client_test.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "docs/probes/drvspike.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/driver-protocol-2026-12-19.md section 5 (drvproto, Opus). Sizing spike (4 h) for making the bot tick-synchronous: 5 to 7 off-loop goroutines touch the game (questboard hand-in and choice, invdesk, feats, pact, cheat gate). Start after dxstepper merges (pacer.go). Headless d2d on the lab at nice 19, at most 2 at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a log-only env switch that logs any exchange made from a goroutine other than the stepping one, with verb, tick and stack; off by default; test
- [x] #2 plain and one-core stretched T6 pairs run with it (as sctail ran them); docs/probes/drvspike.md has a table of off-owner call sites with counts
- [x] #3 the record says whether divergence record 169580 (extra debug itemat, one-core run) is one of them
<!-- AC:END -->
