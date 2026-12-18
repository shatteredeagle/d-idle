---
id: TASK-75071
title: 'readlean2: fewer allocations in the control-socket line reader and parsers'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
milestone: m-21
dependencies: []
priority: high
ordinal: 69022000
card: "readlean2"
branch: agent/readlean2
lane: next
verified: U
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/parse.go"
  - "internal/d2dsrc/jsonx.go"
  - "internal/d2dctl/readlean2_bench_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of readlean (TASK-75060, partial: bytes target met, 750-alloc target missed: BenchmarkReadFight 435743 B / 1350 allocs to 293429 B / 973). Owner priority 1 is d2bot performance. What remains, all outside readlean's owns: internal/d2dctl/client.go readLine about 166 allocs, internal/d2dctl/parse.go strings.Fields about 134, internal/d2dsrc/jsonx.go about 90, plus ItemExtra map boxing about 80 (check where it lives: d2dsrc items.go or d2.Item; widen owns and say so). Goal: BenchmarkReadFight at or under 750 allocs and 300 KB with TestReadLeanEqualsOld (six fixtures, digests from the parent commit) unchanged and green; wire format unchanged; Windows vet of didlebundle/didleupdate clean. No decision change. Say merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fight-sized read at or under 750 allocs and 300 KB, equality test unchanged
<!-- AC:END -->
