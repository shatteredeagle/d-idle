---
id: TASK-75857
title: >-
  invclock: a virtual-clock jump across a game relaunch must not fire
  mode-no-exit
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T01:28:00Z'
updated_date: '2026-12-26T04:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75788
priority: medium
ordinal: 69397000
card: "invclock"
no_milestone: "follows stalldump2 75788 (lane-lab evidence SXPC6683)"
branch: agent/invclock
lane: next
verify: live
verified: offline
result: "merged, not verified live: invariants.go restarts the since-timers when two ticks are more than 30 s apart (invStepGap); root cause V: the virtual clock really ran 33383 s (about 12x wall, pace lines) while one runner call blocked across a death and a fresh game, the monitor is not wrong about the clock; no-state-read still reports the gap"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned Sorceress arm with deaths and relaunches: zero 'invariant mode-no-exit' with for= above 3600 s; the stall dump shows no frozen goroutine"
started: 2026-12-25
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 -run Invariant ./internal/bot (new TestInvariantClockStepIsNotAStall fails without the fix, two states, two heroes); go vet ./internal/bot; tools/preflight-local.sh clean
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence from lane-lab (SXPC6683, pin 8deaa178cf with stalldump2 c3cb3c94f9, Earned, writes after start 0; arm dir under the andyrecert night-2026-12-24-AF folder, dumps pprof/stall-goroutine1-224853.txt and ...2-224923.txt, hit in out/*.bot.log.zst, grep 'invariant mode-no-exit'): wall 17:48:53 'state=resupplying step="Going to town (crowd abandon)" for=33383s without progress' with deaths 33, relaunches 88, safetyLatMaxMs 33381600 (the same gap). Dump 1: the main goroutine is in Runner.step -> finishRecovery -> resetForCorpse -> corpseFreshGame -> tryFreshGameDiff -> Cycler.NewGame -> EnterGame -> Proc.Start -> Proc.Alive -> Client.Ping blocked in readRaw on the d2d control socket. Dump 2 (+31 s wall): not stuck, deaths 34, new game, area 28, in a fight. Reading (J): a ~9.3 h virtual-clock gap across a death -> fresh-game relaunch, not a frozen loop; the invariant has no exemption (invModes resupplying Secs 600). Same class as palrepl 6394 (card 75788 read: stall = one blocked input call). Scope: the monitor (invariants.go) must treat a clock discontinuity and a relaunch edge as no signal, not as time without progress; if the gap itself is a clock bug outside owns (Proc/clock), STOP and report with the evidence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A rig test feeds the monitor one observation whose clock jumps by 33383 s (state resupplying, step 'Going to town (crowd abandon)') right after a relaunch/fresh-game edge and asserts no mode-no-exit hit; a real stall of the same state and step of 1200 s of consecutive ticks still hits; two states (resupplying and one other mode)
- [x] #2 Root cause named: where the 33380 s virtual gap comes from (clock source across Proc.Start / the d2d control socket Ping, or the lockstep clock); the card says V or U for it
- [x] #3 go vet and go test -p 1 -run Invariant ./internal/bot pass
- [ ] #4 Live check: an Earned Sorceress arm with deaths and relaunches: zero 'invariant mode-no-exit' with for= above 3600 s; the stall dump shows no frozen goroutine (live check)
<!-- AC:END -->
