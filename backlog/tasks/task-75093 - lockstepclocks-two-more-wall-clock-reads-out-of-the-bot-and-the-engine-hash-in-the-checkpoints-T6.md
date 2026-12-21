---
id: TASK-75093
title: >-
  lockstepclocks: two more wall-clock reads out of the bot, and the engine hash
  in the checkpoints (T6)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T21:03:00Z'
updated_date: '2026-12-19T03:08:00Z'
labels:
  - bot
  - bug
  - lane-core
milestone: m-14
dependencies: []
priority: high
ordinal: 69028000
card: "lockstepclocks"
branch: agent/lockstepclocks
lane: next
verified: live
owns:
  - "internal/d2dsrc/items.go"
  - "internal/points/desk.go"
  - "internal/d2dctl/checkpoint.go"
  - "internal/d2dsrc/lockstepclocks_test.go"
  - "internal/points/desk_lockstep_test.go"
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_hash_test.go"
  - "internal/d2dsrc/source.go"
  - "internal/d2denv/env.go"
  - "cmd/d2bot/pointswire.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): the two wall-clock reads (presets age, Desk.fresh poll) are gone: sr-p5-t6-rerun2.md (V) is GREEN, five same-seed full-bot runs identical to 12,000 ticks with engine hash in the checkpoints; later stretches (stretch3, stretch5) identical through 243 checkpoints. Original result: merged, not verified live; T6 re-run is the proof (srt6rerun follow-up). Presets age: d2dsrc.Options.Now (env.go passes the LateClock). Desk.fresh: unchanged code, Config.Now/Sleep already existed, pointswire.go now wires the env clock. Checkpoint verb list lives in journal.go (not checkpoint.go); hash is optional there (err reply from a stock d2d skips it)."
evidence: "go vet and go test -p 1 ./internal/d2dsrc ./internal/points ./internal/d2dctl ./internal/d2dinput ./internal/d2denv ./cmd/d2bot (ok); GOOS=windows go vet ./cmd/d2bot ./internal/d2dctl (clean).; cleanup 2026-12-20: docs/probes/sr-p5-t6-rerun2.md, sr-p5-t6-stretch3.md; merge 8385ccb902 (agent/lockstepclocks)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/sr-p5-t6-rerun.md (card srt6rerun, branch agent/sr-t6rerun; 5 same-seed headless runs, 12,000 ticks, d2ddet compare -ignore state): after lockstepalloc, spends are at the same ticks, but two more wall-clock reads break T6: (1) internal/d2dsrc/items.go: Source.presets caches 'debug presets' with a 2 s WALL-clock age (presetMaxAge): first divergence at tick 4200; (2) internal/points/desk.go Desk.fresh: polls the read-back about 40 times on a 150 ms WALL sleep with a 6 s wall deadline: next divergence at tick 4426/4576. With both removed locally and the engine hash added to the checkpoints, all 48 checkpoints to tick 12000 were equal in 5 runs (engine hash included); only the run-end save at ticks 12151-12172 differed (cause untraced, U). Fix: use the env clock (lockstep time in lockstep, wall time otherwise) for both; add 'hash' to d2dctl.CheckpointVerbs (the engine's hash verb exists in the P5 d2d); tests with the fake clock; live wall-clock behaviour unchanged; two builds for the points desk. Result: merged, not verified live; then T6 re-run on main (srt6rerun follow-up, lane-lab).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 both reads on the env clock, hash in the checkpoint verbs, fake-clock tests
<!-- AC:END -->
