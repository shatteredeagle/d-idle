---
id: TASK-75030
title: 'd2botprof: live pprof of d2bot (idle and fighting, 60 s each)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-18T06:37:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-23
dependencies: []
priority: high
ordinal: 69002000
card: "d2botprof"
branch: agent/d2botprofdoc
lane: next
verified: U
controls: "n/a: a profile run, no measured claim and no gate weight; numbers are read from the saved pprof files"
result: "merged, not verified live beyond the profile run (a profile run, not a gate run)"
evidence: "docs/probes/d2bot-cpu-live-profile-2026-12-18.md; top-cum/top-flat/ps files of the lab run GQP3/profile"
owns:
  - "docs/probes/d2bot-cpu-live-profile-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of d2botcpu (TASK-75023, lane-bot, branch agent/d2botcpu; checklist in section 5 of docs/probes/d2bot-cpu-profile-2026-12-18.md). The code read found no hot loop in cmd/d2bot; the 110-125% of a core per slot is probably the poll loop, the d2d snapshot decode and the guard in internal/ (UNVERIFIED). A live profile needs no code change: start the next lab run with D2BOT_PPROF_HTTP=1, take a 60 s idle and a 60 s fighting CPU profile, save the top 10 by cumulative time in the doc. Only on a run lane-lab starts anyway; no extra slot, no restart of running slots; mark it a profile run, not a gate run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 idle and fighting 60 s profiles with top 10 cumulative in the probe doc
- [x] #2 CPU per slot before and after stated
<!-- AC:END -->
