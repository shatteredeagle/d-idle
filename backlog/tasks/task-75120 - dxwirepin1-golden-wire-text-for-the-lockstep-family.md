---
id: TASK-75120
title: 'dxwirepin1: golden wire text for the lockstep family'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies: []
priority: medium
ordinal: 69047000
card: "dxwirepin1"
branch: agent/dxwirepin1
lane: next
verified: U
owns:
  - "internal/d2dctl/wire_lockstep_test.go"
  - "internal/d2dctl/testdata/wire/lockstep.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 2, NOW, 3 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lockstep.txt holds request lines and full replies for clock, step 1, step 50, step 3 render, lockstep on/off/status, hash, events since 0, an unknown verb and step on a free-running game, in one documented block format; the source of each block is named (recorded from a binary by hash, or from the fork record and tagged U until dxwirelive replaces it)
- [ ] #2 the test feeds every block through the client's real parser (parseClock, the journal ReplyHash and tick rule) via the in-process fake and checks parsed values and the exact request text of Step, StepRender, Clock and the freezer
- [ ] #3 a second table lists tokens the journal masks (clock=, the frame counter) and why
- [ ] #4 go test -p 1 ./internal/d2dctl passes; no production file changes
<!-- AC:END -->
