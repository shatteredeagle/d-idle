---
id: TASK-75035
title: 'd2botgc: cut the allocation rate of the d2bot poll path (GC is about half of its CPU)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T08:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69006000
card: "d2botgc"
branch: agent/d2botgc
lane: next
verified: U
owns:
  - "internal/d2dsrc/"
  - "internal/combat/friend.go"
  - "cmd/d2bot/"
exclusive: []
contracts: []
updated_date: '2026-12-18 09:05'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Live profile on a quiet host (docs/probes/d2bot-cpu-live-profile-2026-12-18.md, profile files in ~/.cache/andyrecert/night-2026-12-18/GQP3/profile/): d2bot uses about 107% of a core near idle and 160% fighting; Go GC background mark workers are 39-46% of samples, runner.step 31-50%, combat.Friendlies 19% cumulative at game start, sweepPass 25%, d2denv.LateClock.Sleep 21%. So the cost is allocation, not a hot loop (matches the d2botcpu code read). Do the d2botcpu follow-ups that attack allocations: internal/d2dsrc decode without map[string]any (41% of 68 KB and 1015 allocs per read), combat Friendlies/FriendlyWhyOf map rebuilt per call, friendCat.Monster 1.3 KB per call, scanSaves every 30 s; measure with go test -bench -benchmem and a profile on a lab run. Also check the runtime.(*bucket).mp node (17% flat while fighting): UNVERIFIED whether it comes from MemProfileRate with the pprof listener on (a profile-only artifact); if so set it only when D2BOT_PPROF_HTTP=1. No change in decisions: same-seed equality tests (TestDisplayFrameUnchanged, TestFriendsOncePerSnapshotMatchesPerUnit style) for Sorceress and Paladin. Done when: allocations per snapshot down with numbers, d2bot CPU per slot before/after from a lab profile (say verified live or not).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 benchmarks with allocs/op before and after for the touched paths
- [ ] #2 decision-equality tests for two builds
- [ ] #3 bucket.mp node explained
<!-- AC:END -->
