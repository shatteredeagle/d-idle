---
id: TASK-75438
title: 'dumpinstr: lab sidecar stall dumps every 30 s, untruncated status files with life, a d2dtrace counter pair'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T20:04:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69239000
card: "dumpinstr"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/dumpinstr
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next stall episode over 1216 s has two dumps 30 s apart plus the status read plus counters"
owns:
  - "tools/provingground/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-75244 stalldump criterion 1 (docs/probes/stalldump-2026-12-20.md on agent/stalldumpclose): existing dumps are 5 s apart, status files cut at ~609 bytes (SXQD lost the life field), no before/after counter pair, SXQN dumps taken 3 min before the stall. Narrow owns to the real sidecar script path (find it under tools/provingground or the lab ops repo; if it lives in the private ops repo the card goes to lane-lab as text only).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 sidecar writes goroutine dumps 30 s apart during a stall episode (two or more per episode)
- [ ] #2 status files are not truncated at about 609 bytes and carry the life field
- [ ] #3 d2dtrace step and dump counters are written once before and once after the dump pair
- [ ] #4 Live check: the next stall episode over 1216 s has two dumps 30 s apart plus the status read plus counters (live check)
<!-- AC:END -->
