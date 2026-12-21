---
id: TASK-75124
title: 'dxwirepin3: golden wire text for input, command, item and session verbs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
updated_date: '2026-12-20T04:20:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75119
priority: medium
ordinal: 69051000
card: "dxwirepin3"
branch: agent/dxwirepins
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): golden wire text for the input, command, item and session verbs family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. Original result: merged, not verified live: input.txt holds 78 reply blocks (4 V copied from recorded lab transcripts, 63 S from the d2dctl tests and fork docs, 11 U guesses: merc verbs, personalize, portal take and refusal, buy fill, state/dump edits are S); the request text of 42 plain methods is a table in the test, the priming click rule is pinned as sequences, 9 composite methods (HoverClick, UseItem, SelectTab, BuyItem, SellItem, MoveGold, RepairAll, CastTP, ChooseWaypoint) as request sequences; no block is hash-recorded, dxwirelive replaces the S and U ones; no production file changed"
evidence: "go test -p 1 -count=1 -run TestWireInput ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; tools/preflight-local.sh; cleanup 2026-12-20: internal/d2dctl wire tests and testdata/wire files on origin/main; follow-up TASK-75127; merge 0c19d46481 (agent/dxwirepins)"
owns:
  - "internal/d2dctl/wire_input_test.go"
  - "internal/d2dctl/testdata/wire/input.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 6, NOW, 4 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 request text pinned for every method of families 8, 9, 10 and 19 (click, rclick, move, key, text, wheel, every cmd, buy, sell, waypoint, portal, pickup, menu choose, item and gold verbs, quest, labels, save, quit), table driven
- [x] #2 reply blocks for the verbs that answer with data or a named refusal, parsed by the typed methods
- [x] #3 the priming click rule (Kick before cmd move and cmd interact) is pinned as a sequence
- [x] #4 no production file changes
<!-- AC:END -->
