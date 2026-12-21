---
id: TASK-75053
title: 'pacecpu: CPU seconds per game hour on the pace line'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:55:00Z'
updated_date: '2026-12-18T17:29:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69015000
card: "pacecpu"
branch: agent/pacecpu
lane: now
verified: live
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/pace_cpu_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): pace line carries cpu_s and cpu_s_per_game_hour: 8543 pace lines across 73 earned arm logs of night-2026-12-18-L (e.g. cpu_s_per_game_hour 90.6 in GA6186). Original result: merged, not verified live. Grep the d2bot log for the pace line: fields cpu_s and cpu_s_per_game_hour (absent where /proc is missing)."
evidence: "go test -p 1 -run PaceCPU|ParseProcStat ./cmd/d2bot ok; GOOS=windows go vet ./cmd/d2bot clean; cleanup 2026-12-20: grep cpu_s_per_game_hour in the bot.log.zst of GA6186 and 72 other arms (writes after start 0); merge 3f1ea4ef47 (agent/pacecpu)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). P1: the unit for slot cost is CPU seconds per game hour (ps percent is the wrong unit in lockstep: a slot runs at 5-23 game seconds per wall second). Add cumulative process CPU seconds and CPU seconds per game hour to the pace line (logPace in cmd/d2bot/d2dbackend.go); a platform without the counter logs the field as absent (Windows vet clean: GOOS=windows go vet ./cmd/d2bot); unit test of the arithmetic with a fake reader. Ship on; no decision change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pace line carries cpu_s and cpu_s_per_game_hour; fake-reader test; Windows vet clean
<!-- AC:END -->
