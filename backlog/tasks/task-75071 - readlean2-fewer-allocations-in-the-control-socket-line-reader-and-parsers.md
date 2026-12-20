---
id: TASK-75071
title: 'readlean2: fewer allocations in the control-socket line reader and parsers'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:14:00Z'
updated_date: '2026-12-18T18:13:00Z'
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
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): allocation cut in the control-socket line reader and parsers; TestParseMonsterEqualsOld and TestFightReplyLines are the proof. The result said it needed agent/readlean: its BenchmarkReadFight and TestReadLeanEqualsOld are now on main (internal/d2dsrc/readlean_bench_test.go). No play change. Original result: merged, not verified live. Needs the readlean branch (agent/readlean, its BenchmarkReadFight and TestReadLeanEqualsOld are not on main). Measured on that branch plus this one: BenchmarkReadFight 289835 B / 969 allocs to 255393 B / 530 allocs, six equality digests green. On main alone, new BenchmarkFightReads in d2dctl: 113631 B / 609 allocs to 107314 B / 118 allocs. Line reader: one string per reply; ParseMonster: stack tokens, name as substring, no Split/Join. jsonx.go untouched (target met without it)."
evidence: "go test -p 1 ./internal/d2dctl (TestParseMonsterEqualsOld vs the old function, TestFightReplyLines); go test -bench Fight -benchmem on the readlean tip with these files copied in; cleanup 2026-12-20: internal/d2dsrc/readlean_bench_test.go and internal/d2dctl tests on origin/main; merge ddcb20153e (agent/readlean2)"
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
- [x] #1 fight-sized read at or under 750 allocs and 300 KB, equality test unchanged
<!-- AC:END -->
