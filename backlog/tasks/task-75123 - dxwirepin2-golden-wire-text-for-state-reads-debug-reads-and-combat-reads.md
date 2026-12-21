---
id: TASK-75123
title: 'dxwirepin2: golden wire text for state reads, debug reads and combat reads'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
updated_date: '2026-12-20T04:20:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75119
priority: medium
ordinal: 69050000
card: "dxwirepin2"
branch: agent/dxwirepins
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): golden wire text for the state, debug and combat reads family is on main with its replay test; the blocks tagged U or S are to be replaced against a real binary by card dxwirelive (TASK-75127), so this card needs no live check of its own. Original result: merged, not verified live: 59 blocks in reads.txt: 23 V (payload copied from recorded lab transcripts under docs/probes and the doors fixtures, status line rebuilt, binary hash not recorded), 26 S (fixtures and test constants of the fork records), 10 U (guesses: charselect and no-scene state, objectlist, missiles, corpses, passives, states-unknown, warps with click columns, dump unknown verb, the >64 KiB line is built by the test); no block is hash-recorded, dxwirelive replaces the S and U ones; client-side replay through the real Client, typed methods and parsers; no production file changed"
evidence: "go test -p 1 -count=1 -run TestWireReads ./internal/d2dctl; GOOS=windows go vet ./internal/d2dctl; tools/preflight-local.sh; cleanup 2026-12-20: internal/d2dctl wire tests and testdata/wire files on origin/main; follow-up TASK-75127; merge 0c19d46481 (agent/dxwirepins)"
owns:
  - "internal/d2dctl/wire_reads_test.go"
  - "internal/d2dctl/testdata/wire/reads.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 5, NOW, 4 h, Sonnet. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 blocks for ping, info, state (in game, character select, menu open), each dump section the bot asks for (player, stats, skills, items, quests, ui, merc, time, vendor), the lists (monsters, npcs, ground, items, menu), caps, and every debug read of verb-map families 6 and 7
- [x] #2 each block is parsed by the bot's own parser (internal/d2dctl/parse.go and the typed methods) and a few fields per block are asserted; an unknown token is allowed, a missing asserted token fails with its name
- [x] #3 a reply line over 64 KiB (the debug levelmonsters case) is one of the blocks
- [x] #4 existing fixtures under internal/d2dctl/testdata are reused; the result says how many blocks are from a real binary and how many are U
<!-- AC:END -->
