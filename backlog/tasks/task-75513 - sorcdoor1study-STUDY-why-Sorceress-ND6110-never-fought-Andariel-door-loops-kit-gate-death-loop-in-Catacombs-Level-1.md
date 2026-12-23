---
id: TASK-75513
title: 'sorcdoor1study: STUDY, why Sorceress ND6110 never fought Andariel (door loops, kit gate, death loop in Catacombs Level 1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T06:29:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "sorcdoor1study"
no_milestone: "study first for lab card 75512 sorcdoor1 (agent/labbugs2)"
branch: agent/sorcdoor1study
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: doc only; the fix card follows once the cause is V"
started: 2026-12-23
owns:
  - "docs/probes/sorcdoor1-cause-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23: sorcdoor1 (TASK-75512, lab card on agent/labbugs2) is the Sorceress Act 1 blocker, priority. Study first, no fix until the cause is V. Logs: ~/.cache/andyrecert/night-2026-12-18-L/SXND6110/level*/out/*bot.log.zst (stream with zstdcat | grep, no big copies in /tmp).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doc names which loop dominates the 4000 vmin of ND6110 (door, kit gate, death loop), each claim tagged V/U with log line counts and file:line of the code that emits it
- [ ] #2 doc says whether an offline repro with mem.Fake is possible and gives the ranked fix candidates; no code edited
- [ ] #3 Live check: n/a: doc only; the fix card follows once the cause is V (live check)
<!-- AC:END -->
