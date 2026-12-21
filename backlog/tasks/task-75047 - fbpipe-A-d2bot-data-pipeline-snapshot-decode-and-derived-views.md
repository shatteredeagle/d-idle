---
id: TASK-75047
title: 'fbpipe: A: d2bot data pipeline, snapshot decode and derived views'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:41:00Z'
updated_date: '2026-12-18T15:16:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fbpipe"
branch: agent/fbpipe
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): review report only; the report is on main and its proposed cards were filed as text, no behaviour to check live. Original result: merged, not verified live; review only. Report docs/probes/fable-review-fbpipe-2026-12-18.md: five ranked groups (memory-profile bucket walk that grows with uptime and is not a listener artifact; a fight-sized snapshot read allocates 413 KB and 1030 objects, about 30 percent plain waste; every reader pays a whole read; sell count judged up to four times per choresDue, goal.go patch as text; shared friendly set), a table of the rest and seven proposed cards as text. Build-specific: nothing."
evidence: "go tool pprof -top -cum and -peek on cpu-w1.pprof and cpu-w2.pprof of lab run dir GQP3/profile; on the worker host at nice 19: go test -p 1 -count=1 ./internal/d2dsrc -run XXX -bench ReadLate -benchmem -memprofile (45710 B/op, 289 allocs/op), a temporary fight-sized benchmark (413002 B/op, 1030 allocs/op; file not committed), go test -bench on ./internal/combat, ./internal/bot, ./cmd/d2bot; no lab run, no game.; cleanup 2026-12-20: docs/probes/fable-review-fbpipe-2026-12-18.md present on origin/main (checked 2026-12-20); merge 2c2e161417 (agent/fbpipe)"
owns:
  - "docs/probes/fable-review-fbpipe-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Where each snapshot comes from and what is built from it (internal/d2dsrc decode, derived views: friendly sets, unit lists, display frames), what is rebuilt per tick or call, remaining allocations, buffer reuse and sharing, the GC pressure behind 39-46% mark workers. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
