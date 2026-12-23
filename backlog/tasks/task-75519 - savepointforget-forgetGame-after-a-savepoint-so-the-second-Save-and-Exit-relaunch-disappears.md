---
id: TASK-75519
title: >-
  savepointforget: forgetGame after a savepoint so the second Save and Exit
  relaunch disappears
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T07:11:00Z'
updated_date: '2026-12-23T08:31:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69285000
card: "savepointforget"
no_milestone: "from docs/probes/sorcdoor1-cause-2026-12-23.md ranked fix 4 (agent/sorcdoor1study 190c1e1381)"
branch: agent/savepointforget
lane: next
verify: live
verified: U
result: "merged, not verified live: savePointStep now calls forgetGame after the relaunch (savepoint.go); goal.go untouched; effcfg hash unchanged f107771bd2a4"
evidence: "go test -p 1 ./internal/bot ok; TestSavePointForgetsClearedAreas failed before the fix (Sorceress, Paladin), passes after"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned arm log: relaunchBy savepoint count no longer paired with an extra newgame within one minute"
started: 2026-12-23
owns:
  - "internal/bot/savepoint.go"
  - "internal/bot/goal.go"
  - "internal/bot/savepointforget_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Study (V code, U exact sequence): 215 of 249 savepoints are followed within one game minute by a newgame ('Starting a fresh game': state recovering -> in_town); savepoint.go:164, task.go:47, goal.go:242 forgetGame. Benefit: fewer relaunches and fewer 88-second stalls, not Andariel itself. Small.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 after a savepoint relaunch the runner calls forgetGame (or takes the fresh game as the save) so the second Save and Exit does not happen; test on two classes
- [x] #2 effcfg --app --check reported (code only: expected no move); goal.go touched only if needed (hot file, one branch today)
- [ ] #3 Live check: an earned arm log: relaunchBy savepoint count no longer paired with an extra newgame within one minute (live check)
<!-- AC:END -->
