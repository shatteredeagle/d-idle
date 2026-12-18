---
id: TASK-75052
title: 'replanboard: one level re-plan per level on the board and hold paths (cancel storm)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T14:54:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69014000
card: "replanboard"
branch: agent/replanboard
lane: now
verified: U
owns:
  - "internal/bot/loop.go"
  - "internal/bot/replan_board_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. guardOnce stamps ob.stepLevel on a level-change re-plan, so board and hold paths cancel once per level (play changes on purpose, inside a storm only). Earned or zero-write run: grep the bot log for 'action cancelled: re-plan' with why 'character level changed'; count must be at most the levels gained. Build-specific part: none."
evidence: "go test -p 1 ./internal/bot (TestLevelUpOnTheBoardPathReplansOnce, Sorceress and Paladin, fails without the stamp: 4 cancels vs 1); TASK-1143 tests green"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). Finding 2 (V): 4,466 'action cancelled: re-plan why=character level changed' lines in the profiled run (1,407 inside window w1; 3,280 and 7,887 in two other Paladin logs, about 1,300 in two Sorceress logs). ob.stepLevel is refreshed only in target() (goal.go:1063-1068); the board path returns before it (goal.go:122-127), so after a level-up inside a quest chunk every guard look (every step) cancels the action again (replanCause loop.go:1359-1365; guardOnce loop.go:1285). Fix (not a hot file, goal.go untouched): when the cause is the level change, stamp ob.stepLevel = snap.Player.Level under obMu before cancel(errReplan), so every path re-plans once per level. Test: reach-level goal held by the board and a level-up during clearing gives exactly one errReplan (default Sorceress and one other class); TASK-1143 tests stay green. This changes play on purpose (inside a storm only): result must say 'merged, not verified live' until an earned or zero-write run shows the count of that log line is at most the levels gained.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one errReplan per level on board and hold paths, two-class test, TASK-1143 tests green
<!-- AC:END -->
