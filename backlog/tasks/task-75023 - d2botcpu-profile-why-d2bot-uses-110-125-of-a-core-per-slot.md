---
id: TASK-75023
title: 'd2botcpu: profile why d2bot uses 110-125% of a core per slot'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-18T05:23:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 68998000
card: "d2botcpu"
branch: agent/d2botcpu
lane: now
verified: U
controls: TODO
partial: true
partial_reason: "AC 1 and the per-slot part of AC 2 need a running lab slot with D2BOT_PPROF_HTTP=1; offline numbers and the checklist are in the probe doc"
result: "merged, not verified live. Offline benchmarks only: display.frame 131 us -> 25 us and unitSource.Units 505 us -> 18 us per call on a fight-sized snapshot; cmd/d2bot has no hot loop, so the 110 percent per slot is not explained here (likely internal/). AC 1 (live idle and fighting profile) is open: needs a lab slot, checklist in the probe doc."
evidence: "go test -bench 'Display|Units' ./cmd/d2bot (before and after in docs/probes/d2bot-cpu-profile-2026-12-18.md); TestDisplayFrameUnchanged, TestFriendsOncePerSnapshotMatchesPerUnit"
owns:
  - "docs/probes/d2bot-cpu-profile-2026-12-18.md"
  - "cmd/d2bot/"
exclusive: []
contracts: []
updated_date: '2026-12-18 07:17'
remaining: "AC 1 pprof of an idle and a fighting slot and AC 2 cheap hot spots, both need a running lab slot with D2BOT_PPROF_HTTP=1. (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request 2026-12-18 (high priority). On the worker host each d2bot process uses about 110-125% of a core while d2d uses 30-45% (one snapshot 00:22, 7 slots, load 26-28 on 16 cores). A bot that mostly waits should not need more than one core. Find the hot spots with pprof (CPU profile of one idle slot and one fighting slot, 60 s each, from an existing run; do not stop or restart the lab slots), list the top 10 by cumulative time, and fix the cheap ones (polling loops, repeated memory reads, board writes) in cmd/d2bot only; larger fixes go in the report as follow-up cards. Done when: profile numbers before and after on the same scenario, d2bot CPU per slot reported, no behaviour change in decisions (same seed gives same journal for a short scripted run).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pprof profile of an idle and a fighting slot with top 10 in docs/probes/d2bot-cpu-profile-2026-12-18.md
- [ ] #2 cheap hot spots fixed with before/after CPU per slot
- [x] #3 follow-up cards listed for larger fixes
<!-- AC:END -->
