---
id: TASK-75120
title: 'dxwirepin1: golden wire text for the lockstep family'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
updated_date: '2026-12-19T19:01:00Z'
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
verified: offline
owns:
  - "internal/d2dctl/wire_lockstep_test.go"
  - "internal/d2dctl/testdata/wire/lockstep.txt"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): golden wire text for the lockstep family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. Original result: merged, not verified live: 12 blocks in lockstep.txt, none recorded from a binary (8 tagged S from docs/d2d-fork.md, 4 tagged U; dxwirelive replaces them); client-side replay of Step, StepRender, Clock, the freezer and the journal tick/ReplyHash rule; no production file changed"
evidence: "go test -p 1 ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; tools/preflight-local.sh; cleanup 2026-12-20: internal/d2dctl wire tests and testdata/wire files on origin/main; follow-up TASK-75127; merge 24d8e3c3b7 (agent/dxwirepin1)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 2, NOW, 3 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lockstep.txt holds request lines and full replies for clock, step 1, step 50, step 3 render, lockstep on/off/status, hash, events since 0, an unknown verb and step on a free-running game, in one documented block format; the source of each block is named (recorded from a binary by hash, or from the fork record and tagged U until dxwirelive replaces it)
- [x] #2 the test feeds every block through the client's real parser (parseClock, the journal ReplyHash and tick rule) via the in-process fake and checks parsed values and the exact request text of Step, StepRender, Clock and the freezer
- [x] #3 a second table lists tokens the journal masks (clock=, the frame counter) and why
- [x] #4 go test -p 1 ./internal/d2dctl passes; no production file changes
<!-- AC:END -->
