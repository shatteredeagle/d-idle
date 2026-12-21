---
id: TASK-75112
title: >-
  lockstepclocks2: tooltip age, link guard throttle and link wait on the env
  clock
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
updated_date: '2026-12-19T17:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69041000
card: "lockstepclocks2"
branch: agent/sclockstep2
lane: next
verified: live
owns:
  - "internal/d2dsrc/tooltips.go"
  - "internal/d2dsrc/tooltips_test.go"
  - "internal/d2denv/linkguard.go"
  - "internal/d2denv/linkguard_test.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/world_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): tooltip age, link guard throttle and link wait run on the env clock; the stretched T6 runs with this card on main (sr-p5-t6-stretch.md names sclockstep2 present) and the clean-main stretch5 are identical through 243 equal checkpoints (headless, V). Original result: tooltip age (tooltips.go), link guard throttle (linkguard.go, via linkThrottle) and the link wait deadline, LinkIdle and wait timing (world.go waitLinked) now read Options.Now, which d2denv wires to the env clock (Pacer virtual time under lockstep, wall otherwise); fake-clock tests for all three. Link wait under lockstep: it should not occur (S, fork 5051ddd36: main.cpp:2347 and lockstep.cpp:96 set wait_for_level_builds when lockstep is on, and GameData::poll_levels, gamedata.cpp:2595, then installs every pending built-level job on its first tick; V: no saved lockstep log has a link wait over line, det-p7 and the five runs of runendsave, and every arrival logged pending 0). It is not excluded for a neighbour outside kBuiltLevels or act 1 (gamedata.cpp want_level skips it, so pending could stay above 0: U, not reached in any run); if it happens it now runs on virtual time (Poll steps the Pacer), so it is deterministic. Wall mode unchanged. Offline only, merged-not-verified-live beyond the five-run lab compare of card runendsave."
evidence: "go test -p 1 ./internal/d2dsrc ./internal/d2denv ./internal/d2dworld ok; tests TestTooltipAgeUsesTheInjectedClock, TestLinkThrottleUsesTheInjectedClock, TestLinkWaitRunsOnTheInjectedClock; GOOS=windows go vet ok; cleanup 2026-12-20: docs/probes/sr-p5-t6-stretch.md, sr-p5-t6-stretch5.md; merge b20d8ce42c (agent/sclockstep2)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F4: tooltips.go:48, linkguard.go:49, world.go:282.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 no time.Now or time.Since in the three paths when the clock is a Pacer (test with a fake clock; wall mode unchanged)
- [x] #2 a note in the card result says whether a link wait can happen under lockstep, with the log line or the fork line that decides it
<!-- AC:END -->
