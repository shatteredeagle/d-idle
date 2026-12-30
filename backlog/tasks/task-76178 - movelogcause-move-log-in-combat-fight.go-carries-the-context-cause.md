---
id: TASK-76178
title: 'movelogcause: move log in combat fight.go carries the context cause'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T02:24:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: low
ordinal: 69523000
card: "movelogcause"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/movelogcause
lane: next
verify: live
verified: U
result: "telemetry only, no play change; not verified live. move() logs \"move cut\" with to, err and context.Cause(ctx) when the ctx ended the walk, and fight() logs \"fight cut by its context\" with the cause after the fight-end line. Test uses the harness catalog and sim, not shipped class data (move reads none); two builds: Paladin default and Blizzard."
evidence: "go test -p 1 ./internal/combat (TestMoveLogsContextCause); go vet ./internal/combat; fightenderr2 (#4668) touched noteEnd only, no collision"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "telemetry only"
started: 2026-12-29
owns:
  - "internal/combat/fight.go"
  - "internal/combat/fight_test.go"
  - "backlog/tasks/task-76170 - fightenderr-23-of-64-Andariel-arena-fights-ended-enderror-with-hostiles-left-castfirst.go-318.md"
exclusive: []
contracts: []
updated_date: '2026-12-30 02:49'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Paladin 3610: the 16-fight zero-kill burst at the gate door is the boss runner's 1000 ms slice ending (context deadline exceeded), but the log never says so. Hero lane card, filed by lane-bot at the coordinator's word (TASK-76173 a).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 move() logs context.Cause when the ctx ended the walk (fight.go:1169 currently logs only when ctx.Err()==nil)
- [x] #2 Test; coordinate with fightenderr2 (end=aborted telemetry, #4668) so the two do not collide
- [ ] #3 Live check: telemetry only (live check)
<!-- AC:END -->
