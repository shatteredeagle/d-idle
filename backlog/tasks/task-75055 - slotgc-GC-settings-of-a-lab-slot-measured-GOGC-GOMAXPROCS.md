---
id: TASK-75055
title: 'slotgc: GC settings of a lab slot, measured (GOGC, GOMAXPROCS)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-18T14:55:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-23
dependencies:
  - TASK-75045
priority: medium
ordinal: 69017000
card: "slotgc"
branch: agent/slotgc
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/slot-gc-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbloops-2026-12-18.md (review B, branch agent/fbloops; section numbers there). P3: the GC is 43.5% (w1) and 65.9% (w2) of samples, mProf_Flush grew 2.8 s to 20.1 s between windows. Measure per lab slot: gctrace (cycles per second, live heap), then A/B on same-seed pairs of GOGC (bot.gcPercent knob exists since d2botgogc), GOMAXPROCS, and only with the owner's explicit yes GODEBUG=memprofilerate=0 (it empties the heap guard's profile); CPU seconds per game hour and pace ratio per arm (needs card pacecpu), journals compared with d2ddet compare. Depends on a pin with d2botgc2/3 and on d2botreprof. Choose values for lab slots only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 gctrace numbers and A/B table in the probe doc
<!-- AC:END -->
