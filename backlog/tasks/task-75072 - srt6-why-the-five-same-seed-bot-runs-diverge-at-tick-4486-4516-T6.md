---
id: TASK-75072
title: 'srt6: why the five same-seed bot runs diverge at tick 4486-4516 (T6)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-18T16:16:00Z'
updated_date: '2026-12-18T16:50:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69022000
card: "srt6"
branch: agent/srt6
lane: now
verified: offline
owns:
  - "docs/probes/sr-p5-t6-divergence.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): analysis of the T6 divergence; the cause it named (wall-clock allocator) was fixed by lockstepalloc 75074 and confirmed by sr-p5-t6-rerun.md and sr-p5-t6-rerun2.md (GREEN). Original result: merged, not verified live; analysis. Cause: the 3 s wall-clock auto-allocator goroutine (cmd/d2bot/pointswire.go:192, autoallocwire.go:258) spends the first skill point at a different virtual tick in each run (4486, 4516, 4633, 5341, 8568); bot-side, not an engine fault; fix = drive it from the Pacer under lockstep."
evidence: "journals and bot logs of the det-p5 run dir read with grep/sed/python; docs/probes/sr-p5-t6-divergence.md; cleanup 2026-12-20: docs/probes/sr-p5-t6-divergence.md present on origin/main (checked 2026-12-20); merge 0b4149ede7 (agent/srt6)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-18: look at the T6 divergence before the Opus review after P5. From docs/probes/sr-p5-proof.md (merged): T6 five same-seed full-bot runs of 12,000 ticks equal up to tick 4251-4501, first divergence at ticks 4486-4516, classified bot-side by d2ddet: a 'debug level' refetch appears in some runs only; the 'state' reply differs from tick 15 unless compared with -ignore state; the engine state hash is not in the journal; the runs went one after another under load 22-50. Task (read-only, no new game runs, no lab; offline on the saved journals in ~/d2d-lab/det-p5 and ~/d2d-lab/sr-work/p5-out): find which bot code issues the 'debug level' refetch and why it appears in some runs only (a wall-clock or load-dependent condition? a cache expiry? a poll interval?), and say whether it is bot-side nondeterminism (fixable or excludable in the comparison) or an engine fault. Propose the smallest change that makes T6 meaningful (a fix card text, or an -ignore rule with reasoning) and what a re-run needs. Tag claims V/U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 root cause of the debug level refetch difference named with file:line, bot or engine, proposal for T6
<!-- AC:END -->
