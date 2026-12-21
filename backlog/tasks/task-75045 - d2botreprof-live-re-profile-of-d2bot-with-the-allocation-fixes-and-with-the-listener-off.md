---
id: TASK-75045
title: 'd2botreprof: live re-profile of d2bot with the allocation fixes (and with the listener off)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-18T14:17:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-23
dependencies: []
priority: high
ordinal: 69013000
card: "d2botreprof"
branch: agent/d2botreprof
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/d2bot-cpu-reprofile-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-18: performance first. After d2botgc, d2botgc2 and (when merged) d2botgogc, re-profile d2bot on the first lab run of the new main: same 60 s idle (start) and 60 s fighting windows as docs/probes/d2bot-cpu-live-profile-2026-12-18.md (before: 107% / 165% of a core, GC mark workers 39-46%), plus ps CPU per d2bot and d2d, once with D2BOT_PPROF_HTTP=1 and once without (compare ps CPU) to settle the runtime.(*bucket).mp question. Uses runs lane-lab starts anyway (Sorceress GQ1 for the profile), no extra slot. Report the table before and after; the verdict on what remains (decode, sweep, Friendlies) feeds the next card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 before/after table with GC share and CPU per slot
- [ ] #2 with and without listener ps CPU
<!-- AC:END -->
