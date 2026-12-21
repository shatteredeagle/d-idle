---
id: TASK-74334
title: 'splitpromote: runs stopped after a split record writes_after_start so d2splits promote accepts them'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T19:03:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 68725000
card: "splitpromote"
no_milestone: "act2entry follow-up, coordinator brief 2026-12-12"
branch: agent/splitpromote
lane: later
verified: U
result: "splitStopResult (cmd/d2scenario/splitwatch.go) writes state.writes_after_start from the run ledger count (-1 unknown, never 0) on the D2SCEN_STOP_AFTER_SPLIT path; test TestSplitStopResultRecordsLedgerCount (0,1,4,-1). Unit-tested only, not verified live: promotion of the act2_entry snapshots needs a rerun with this runner."
evidence: "merged to main, merge commit 322a811ee (board-close sweep 2026-12-17: status from the card and git, no new run)"
live_check: "d2splits promote the act2_entry snapshots for both classes from a run stopped by D2SCEN_STOP_AFTER_SPLIT; success = promote accepts the run (writes_after_start recorded, not -1)"
owns:
  - "cmd/d2scenario/splitwatch.go"
  - "cmd/d2scenario/splitwatch_test.go"
  - "cmd/d2scenario/run.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a run stopped by D2SCEN_STOP_AFTER_SPLIT writes state.writes_after_start from the cheats ledger (never a constant)
- [x] #2 test fails on old code, passes on new
- [ ] #3 act2_entry snapshots promoted for both classes (live check)
<!-- AC:END -->
