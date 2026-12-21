---
id: TASK-75044
title: >-
  d2botgc3: switch the remaining per-unit friendly callers to the per-snapshot
  lookup
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:17:00Z'
updated_date: '2026-12-18T14:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69012000
card: "d2botgc3"
branch: agent/d2botgc3
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): remaining friendly callers switched to the per-snapshot lookup; TestFriendlyFnMatchesIsFriendly (Sorceress, Paladin) proves equal answers; benchmark 160133 ns to 3211 ns per 60 monsters; no play change. Original result: merged, not verified live. Callers cmd/d2bot/behaviors.go packYield and internal/d2dcombat/rig.go (Meter.Hostile, yield) now use d2dcombat.FriendlyFn (Friendlies once per snapshot, IsFriendlyIn). Bench 60 monsters per op, per-unit IsFriendly before: 160133 ns, 930 allocs/op, 95723 B; per-snapshot after: 3211 ns, 19 allocs/op, 152 B (the 19 are strings.ToLower in friendlyKind). Report-only lab callers: cmd/bossrun/main.go:166, cmd/fiddyn/arrive.go:273."
evidence: "go test -p 1 ./internal/d2dcombat ./cmd/d2bot; TestFriendlyFnMatchesIsFriendly (Sorceress, Paladin); go test -bench Friendly ./internal/d2dcombat; cleanup 2026-12-20: tests in internal/d2dcombat on origin/main; merge f57f7a49c3 (agent/d2botgc3)"
owns:
  - "cmd/d2bot/behaviors.go"
  - "internal/d2dcombat/rig.go"
  - "internal/d2dcombat/rig_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of d2botgc2 (TASK-75037): callers still on the per-unit IsFriendly in closures: cmd/d2bot/behaviors.go:254 and internal/d2dcombat/rig.go:111 and :133 (both bot lane). Switch them to combat.IsFriendlyIn / FriendlyWhyIn with the per-snapshot Friendlies result. Two callers in the lab lane (cmd/bossrun/main.go:166, cmd/fiddyn/arrive.go:273) are report-only: list them for a lab card. Decisions unchanged: equality tests for Sorceress and Paladin; benchmarks allocs/op before and after.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 three callers switched, equality test for two builds, bench before and after
<!-- AC:END -->
