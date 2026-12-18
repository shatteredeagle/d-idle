---
id: TASK-75059
title: 'memprofrate: choose the memory-profile sampling rate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-18T14:58:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69015000
card: "memprofrate"
branch: agent/memprofrate
lane: next
verified: U
partial: true
partial_reason: "measurement pending: mProf_Flush share and BuckHashSys at process minute 1 and 25, before/after, need a lab slot; the 16 MiB rate is U (reasoned from the 512 KiB default)"
result: "Rate set in init() at 16 MiB (constant memProfileRate, heapguard.go; skipped when GODEBUG sets memprofilerate), not 0. Heap guard runaway test and a new samples test pass. Not verified live; rate U."
evidence: "go test -p 1 -count=1 ./cmd/d2bot -run HeapGuard|MemProfile; go vet ./cmd/d2bot"
owns:
  - "cmd/d2bot/main.go"
  - "cmd/d2bot/heapguard.go"
  - "cmd/d2bot/heapguard_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 18:12'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbpipe-2026-12-18.md (review A, branch agent/fbpipe). Card 2 (start after gcfacts is on main): mProf_Flush is the memory-profile bucket walk each GC cycle (7x growth, 2.8 s to 20 s per 60 s window). Set runtime.MemProfileRate before the first goroutine starts to a sampling rate that keeps the heap guard's heap profile usable (its runaway test must still pass); pick the rate by measurement: quote the mProf_Flush share and BuckHashSys at process minute 1 and minute 25 before and after (gcfacts line). A rate of 0 empties the heap guard's profile: only with the owner's explicit yes. Not a play change, no dark launch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rate set at start, heap guard runaway test passes, mProf_Flush and BuckHashSys before/after
<!-- AC:END -->

## Measurement checklist (lab slot, not run)
1. Build baseline (origin/main) and this branch; run each d2bot ~26 min on the same scenario with the gcfacts line on.
2. At process minute 1 and 25 of each, take a CPU profile (D2BOT_PPROF_HTTP=1, 60 s window) and the gcfacts BuckHashSys; record mProf_Flush share of gcMarkDone and BuckHashSys.
3. Pass: mProf_Flush share at minute 25 near its minute-1 value; BuckHashSys flat. If still growing, try 64 MiB; if heap guard profile gets too thin (fewer than ~20 samples in the runaway test), go finer.
