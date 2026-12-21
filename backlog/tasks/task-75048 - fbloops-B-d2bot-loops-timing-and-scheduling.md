---
id: TASK-75048
title: 'fbloops: B: d2bot loops, timing and scheduling'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:41:00Z'
updated_date: '2026-12-18T15:15:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fbloops"
branch: agent/fbloops
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): review report only; on main, no behaviour to check live. Original result: merged, not verified live; review only. Report docs/probes/fable-review-fbloops-2026-12-18.md: a lockstep slot has no idle state (LateClock.Sleep is the guard, one look per step); a level re-plan cancel storm on the quest-board path sits inside profile window w1; GC cycles and the heap-profile walk are the largest share; cmd/d2bot tickers and scanSaves are under 1.5 percent of a core. Five proposed cards as text, none filed."
evidence: "go tool pprof -peek and -top on cpu-w1.pprof and cpu-w2.pprof of the lab run dir GQP3; verb, step and call-site counts of that run's d2dctl journal; pace and re-plan lines of its bot log; code read at the file:line references in the report. No lab run, no game, no Go change.; cleanup 2026-12-20: docs/probes/fable-review-fbloops-2026-12-18.md present on origin/main (checked 2026-12-20); merge c8c0f20418 (agent/fbloops)"
owns:
  - "docs/probes/fable-review-fbloops-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Goal loop and runner.step (31-50% of samples), sweepPass (about 25%), LateClock.Sleep (21% while fighting), poll rates and tickers, scanSaves every 30 s, work done every tick that could run on change, and what must stay as is for lockstep and clock semantics. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
