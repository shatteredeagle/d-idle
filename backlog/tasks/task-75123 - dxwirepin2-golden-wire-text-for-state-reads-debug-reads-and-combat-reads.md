---
id: TASK-75123
title: 'dxwirepin2: golden wire text for state reads, debug reads and combat reads'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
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
branch: agent/dxwirepin2
lane: next
verified: U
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
- [ ] #1 blocks for ping, info, state (in game, character select, menu open), each dump section the bot asks for (player, stats, skills, items, quests, ui, merc, time, vendor), the lists (monsters, npcs, ground, items, menu), caps, and every debug read of verb-map families 6 and 7
- [ ] #2 each block is parsed by the bot's own parser (internal/d2dctl/parse.go and the typed methods) and a few fields per block are asserted; an unknown token is allowed, a missing asserted token fails with its name
- [ ] #3 a reply line over 64 KiB (the debug levelmonsters case) is one of the blocks
- [ ] #4 existing fixtures under internal/d2dctl/testdata are reused; the result says how many blocks are from a real binary and how many are U
<!-- AC:END -->
