---
id: TASK-75862
title: >-
  pausetown: a self-paused hero with hostiles near goes to town first instead of
  standing and losing life
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T02:16:00Z'
updated_date: '2026-12-26T04:47:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69398000
card: "pausetown"
no_milestone: "evidence SXA26685 (coordinator 2026-12-25)"
branch: agent/pausetown
lane: next
verify: live
verified: offline
result: "merged, not verified live: the failsafe ladder pause step makes one Town.ToTown trip first when hostiles are near and the hero is not in town; none available still pauses; no knob"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned arm with a failsafe pause: during the pause life stays flat (no hostile damage while Paused), the hero is in town or has no hostile within range; bot.log shows the pre-pause town trip"
started: 2026-12-25
owns:
  - "internal/bot/loop.go"
  - "internal/bot/pausetown.go"
  - "internal/bot/pausetown_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 -run 'Failsafe|Pause|Ladder' ./internal/bot ok; TestFailsafePauseGoesToTownWhenHostilesNear fails without the loop.go call (Paladin and Sorceress)
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25: SXA26685 (Amazon 6685, Earned, writes 0): the failsafe ladder (loop.go ~line 841, 'default: pause with a visible error') paused the hero at 18:00:02 in Blood Moor with hostileNear 3 and life 92; while Paused life fell 92 -> 81 -> 74 -> 63 because the paused hero stands where it is. The ladder rungs Esc/town/re-entry/restart were tried but did not move the hero out. Fix: before selfPause, if hostiles are near (snapshot) try the town escape once (portal if it has a scroll/tome, else leave by the nearest means the runner already has, e.g. the same call the death/low-life retreat uses); never loop; no knob. If the existing retreat helper lives outside owns STOP and name the file. Pure bug fix, goes with the normal queue.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rig test: the failsafe ladder reaching the pause step with hostiles near and a town portal or waypoint available sends the hero to town (or away from the hostiles) BEFORE selfPause; with none available it still pauses; two builds (a melee class and a caster)
- [x] #2 The pause itself, its backoff and autoResume are unchanged (existing failsafe tests pass); no knob
- [x] #3 go vet and go test -p 1 -run 'Failsafe|Pause|Ladder' ./internal/bot pass (whole package in the background)
- [ ] #4 Live check: an Earned arm with a failsafe pause: during the pause life stays flat (no hostile damage while Paused), the hero is in town or has no hostile within range; bot.log shows the pre-pause town trip (live check)
<!-- AC:END -->
