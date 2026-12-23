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
result: "doc only; not verified live. Cause named V from the run log: the caster life-100 underground_passage road floor held the hero out of the Catacombs road for 1901 of 3972 minutes (max life 97 at clvl 16), and the stand-in tapper hit its 40-Stop cap at minute 940 so Andariel was never tapped again; doors (97% opened, ~1%), kit gate and deaths are not the loop. Offline repro possible per cause; ranked fixes in the doc."
evidence: "docs/probes/sorcdoor1-cause-2026-12-23.md; zstdcat of the ND6110 bot.log and taps.log with grep and python counters; go run ./cmd/reachcheck (FAIL underground_passage caster first met clvl 17); git show 1c2f70fda2:cmd/d2scenario/tap.go"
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
- [x] #1 doc names which loop dominates the 4000 vmin of ND6110 (door, kit gate, death loop), each claim tagged V/U with log line counts and file:line of the code that emits it
- [x] #2 doc says whether an offline repro with mem.Fake is possible and gives the ranked fix candidates; no code edited
- [ ] #3 Live check: n/a: doc only; the fix card follows once the cause is V (live check)
<!-- AC:END -->
