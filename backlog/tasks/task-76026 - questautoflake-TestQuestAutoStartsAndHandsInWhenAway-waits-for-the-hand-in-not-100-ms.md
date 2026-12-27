---
id: TASK-76026
title: 'questautoflake: TestQuestAutoStartsAndHandsInWhenAway waits for the hand-in, not 100 ms'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T22:01:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69457000
card: "questautoflake"
branch: agent/questautoflake
lane: next
fixes: main-red
verified: U
evidence: "go test -count=200 -p 1 (plain, -race, -cpu 1) -run TestQuestAutoStartsAndHandsInWhenAway$ ./internal/bot: ok x3"
result: "test-only: waits for Next() != DecBusy (Exec.handing stays set during the hand-in dialogue) instead of a 100 ms sleep; -count=200 plain, -race, -cpu 1 all pass on TestQuestAutoStartsAndHandsInWhenAway; fail-before not reproduced; merged, not verified live"
owns:
  - "internal/bot/questauto_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-27 22:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main CI 52174659473 (gates e458e00d8a): questauto_test.go:73 'after: {busy }' once, passed on rerun. Cause: Exec.handing (DecBusy) stays set while the hand-in dialogue runs after the 'talk Akara/reward' line is logged; the test slept a fixed 100 ms. Fix test-only: waitFor Next() != DecBusy. Not on the 0.1.11 tag path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test waits for the board to leave Busy, no wall-clock sleep
- [x] #2 -count=200 plain, -race and -cpu 1 pass
<!-- AC:END -->
