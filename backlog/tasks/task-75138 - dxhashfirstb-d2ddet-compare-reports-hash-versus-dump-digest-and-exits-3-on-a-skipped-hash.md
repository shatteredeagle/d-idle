---
id: TASK-75138
title: 'dxhashfirstb: d2ddet compare reports hash versus dump digest and exits 3 on a skipped hash'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75137
priority: medium
ordinal: 69065000
card: "dxhashfirstb"
branch: agent/dxhashfirstb
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
owns:
  - "cmd/d2ddet/main.go"
  - "cmd/d2ddet/main_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 17 (second half). Same cmd/d2ddet/main.go is owned by d2ddetfloor: sequence them. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2ddet compare exits 3 on a 'skipped:hash' record
- [ ] #2 at the first differing checkpoint it prints whether the engine hash or the dump digest differed first (two columns)
- [ ] #3 tests for both outcomes and for a journal without the capability
<!-- AC:END -->
