---
id: TASK-75788
title: 'stalldump2: goroutine dump while the runner is stalled, not after (SXPR6394)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T16:13:00Z'
updated_date: '2026-12-25T17:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69379000
card: "stalldump2"
no_milestone: "fabletrack #1 stall chain diagnosis; observational, no config change"
branch: agent/stalldump2
lane: next
verified: U
owns:
  - "internal/bot/stallwatch.go"
  - "internal/bot/stallwatch_test.go"
  - "internal/bot/loop.go"
exclusive: []
result: "merged, not verified live; observational: a stall of 60 s or more now leaves a goroutine dump in the log dir (stall-<unix>.txt next to the death log; at most 3 per run), and the stall dump line names state, step and the top runner frames (the d2dctl verb in flight lives outside owns, so the frames stand in)"
evidence: "go test -short -p 1 ./internal/bot (whole package ok); TestStallDumpOncePerEpisode, TestDumpGoroutinesWritesFile; effcfg --app hash 2f84cfaac2d4 unchanged"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 watchSched writes one full goroutine dump (pprof goroutine debug=2) per stall episode into the run's log dir when no runner tick happened for 60 wall seconds, and logs one line naming the file; rig test with a fake blocked tick; effcfg --app hash unchanged
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

NOT-EXERCISED, pin needed: the stall dump line and stall-<unix>.txt need a 60 s stall; no finished arm has a pin containing c3cb3c94f9 (only the still-running night-2026-12-24-AF arms SXBG06687, SXBG16688, SXPC6683, SXPT6684 on 8deaa178cf, no results or label yet), and 0 'stall dump' lines in the 35 finished arms read. Needed: a finished Earned arm on that pin that stalls, or a stall injected in a rig (S1).
