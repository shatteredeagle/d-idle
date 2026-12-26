---
id: TASK-75052
title: >-
  replanboard: one level re-plan per level on the board and hold paths (cancel
  storm)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:54:00Z'
updated_date: '2026-12-26T07:42:00Z'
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
verified: live
result: "merged, mechanism verified live by the assert evaluator (07297452e4, merge dad648a4ca): on a level-change cause the guard stamps ob.stepLevel before the cancel, so board and hold paths re-plan once per level. Card moved to Verify by backlog cleanup 2026-12-20."
evidence: "go test -p 1 -count=1 -run Replan ./internal/bot ok (TestLevelUpOnTheBoardPathReplansOnce, Sorceress and Paladin), re-run 2026-12-20; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 37 arms, none FAIL; e.g. arm SXA26686 seed 6686 pin 8deaa178cf (merge is an ancestor, Earned, writes after start 0), count 8, first at virtual minute 1"
live_check: "next earned or zero-write lab run of either class: count 'action cancelled: re-plan why=character level changed' lines in bot.log; success: at most the number of levels gained in the run (before: 4,466 in the profiled run, docs/probes/fable-review-fbloops-2026-12-18.md)"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/replan_board_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). Finding 2 (V): 4,466 'action cancelled: re-plan why=character level changed' lines in the profiled run (1,407 inside window w1; 3,280 and 7,887 in two other Paladin logs, about 1,300 in two Sorceress logs). ob.stepLevel is refreshed only in target() (goal.go:1063-1068); the board path returns before it (goal.go:122-127), so after a level-up inside a quest chunk every guard look (every step) cancels the action again (replanCause loop.go:1359-1365; guardOnce loop.go:1285). Fix (not a hot file, goal.go untouched): when the cause is the level change, stamp ob.stepLevel = snap.Player.Level under obMu before cancel(errReplan), so every path re-plans once per level. Test: reach-level goal held by the board and a level-up during clearing gives exactly one errReplan (default Sorceress and one other class); TASK-1143 tests stay green. This changes play on purpose (inside a storm only): result must say 'merged, not verified live' until an earned or zero-write run shows the count of that log line is at most the levels gained.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one errReplan per level on board and hold paths, two-class test, TASK-1143 tests green
<!-- AC:END -->
