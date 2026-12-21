---
id: TASK-75051
title: 'fblab: E: lab throughput and logging'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:42:00Z'
updated_date: '2026-12-18T15:29:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fblab"
branch: agent/fblab
lane: now
verified: offline
owns:
  - "docs/probes/fable-review-fblab-2026-12-18.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): review report only; on main (its findings became andyzst 75062, stallwin 75061, slotclean 75078). Original result: merged, not verified live; review only. Report docs/probes/fable-review-fblab-2026-12-18.md: journals are 89 percent of the run disk (60.5 of 68 GB) and compress 11.7 times with zstd -3; logging plus journal is at most 3.5 percent of d2bot CPU (two recorded profiles), so thinning logs buys no slots; the stall watchdog misses the pace line on 35 to 52 percent of polls (400 KB tail against a 0.7 to 1.3 MB median gap); 19 GB of leftover slot folders; the worker host is past its knee at 8 slots (S, ledger pace against load); five proposed cards as text."
evidence: "read-only on the worker host: byte counts per msg and per verb over bot.log and .jnl of night-2026-12-18 seeds 6152 and 6165; go tool pprof -top -cum on GQP3/profile/cpu-w1.pprof and cpu-w2.pprof; zstd -3 -T1 on a 1.09 GB journal (93 MB, 2.9 s); du, df, find -printf; 48 ledger.jsonl lines; no lab run, no game; cleanup 2026-12-20: docs/probes/fable-review-fblab-2026-12-18.md present on origin/main (checked 2026-12-20); merge 559caff20f (agent/fblab)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Each run writes a 180 MB bot.log and 200-500 MB journals, root disk at 97-98 percent, the stall check script is slow on 2 GB logs, worker host load 26-32 with 8 slots: how much CPU and I/O goes to logging, journals and run drivers (tools/provingground, andyrecert), how to fit more runs per host without losing evidence quality. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
