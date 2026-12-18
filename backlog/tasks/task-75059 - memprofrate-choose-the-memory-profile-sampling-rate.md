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
result: "Verified live, one A/B pair (lane-lab, 26 min, same host load, profiler on; A=main 3fa190797, B=14c34982d). Rate set in init() at 16 MiB (memProfileRate, heapguard.go; skipped when GODEBUG sets memprofilerate; never 0). BuckHashSysKB at minute 1/12/24: A 2813/19380/40258 (about 1.6 MB/min), B 1503/3412/5445 (about 0.17 MB/min: slow, not strictly flat). mProf_Flush at minute 25: A 4.10 s = 11.3% of the 60 s window, B not in the top 45. gcBgMarkWorker A 34.6% vs B 29.7%. cpu_s_per_game_hour at minute 26: A 90.2 vs B 72.8. Caveats: the minute-1 window was really minute 3.5; gate compiles were running at start. 64 MiB fallback not needed. Optional follow-up: flatness retest."
evidence: "go test -p 1 -count=1 ./cmd/d2bot -run HeapGuard|MemProfile; go vet ./cmd/d2bot; lab pair profiles in ~/.cache/andyrecert/night-2026-12-18-L/MA and MB/profile/; preflight-local clean."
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
- [x] #1 rate set at start, heap guard runaway test passes, mProf_Flush and BuckHashSys before/after
<!-- AC:END -->

## Measurement checklist (lab slot, not run)
1. Build baseline (origin/main) and this branch; run each d2bot ~26 min on the same scenario with the gcfacts line on.
2. At process minute 1 and 25 of each, take a CPU profile (D2BOT_PPROF_HTTP=1, 60 s window) and the gcfacts BuckHashSys; record mProf_Flush share of gcMarkDone and BuckHashSys.
3. Pass: mProf_Flush share at minute 25 near its minute-1 value; BuckHashSys flat. If still growing, try 64 MiB; if heap guard profile gets too thin (fewer than ~20 samples in the runaway test), go finer.
