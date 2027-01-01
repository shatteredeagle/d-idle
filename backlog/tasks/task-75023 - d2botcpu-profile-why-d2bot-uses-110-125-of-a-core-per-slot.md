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
partial_reason: "AC 2 needs a profile of an Andariel-scale arm where the 110 percent was seen; the clvl 1 lockstep profile is near idle"
result: "merged, not verified live at Andariel scale. Live profile (docs/probes/d2bot-cpu-profile-2026-12-18.md 5a, lab lane, lockstep slot, clvl 1 Necromancer): idle 0.28 percent and fighting 0.6 percent of one core, d2bot threads 0.0 to 0.1 percent; the 110 percent does NOT reproduce there and nothing in cmd/d2bot is hot. Earlier offline wins kept: display.frame 131 us -> 25 us, unitSource.Units 505 us -> 18 us. AC 2 stays open: no live hot spot to fix until an Andariel-scale arm is profiled (needs the owner go and a free slot)."
evidence: "go test -bench 'Display|Units' ./cmd/d2bot (before and after in docs/probes/d2bot-cpu-profile-2026-12-18.md); TestDisplayFrameUnchanged, TestFriendsOncePerSnapshotMatchesPerUnit"
owns:
  - "docs/probes/d2bot-cpu-profile-2026-12-18.md"
  - "cmd/d2bot/"
exclusive: []
contracts: []
updated_date: '2026-12-18 07:17'
remaining: "AC 2: profile a running Andariel arm (owner go, free slot), then fix cheap hot spots in cmd/d2bot."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request 2026-12-18 (high priority). On the worker host each d2bot process uses about 110-125% of a core while d2d uses 30-45% (one snapshot 00:22, 7 slots, load 26-28 on 16 cores). A bot that mostly waits should not need more than one core. Find the hot spots with pprof (CPU profile of one idle slot and one fighting slot, 60 s each, from an existing run; do not stop or restart the lab slots), list the top 10 by cumulative time, and fix the cheap ones (polling loops, repeated memory reads, board writes) in cmd/d2bot only; larger fixes go in the report as follow-up cards. Done when: profile numbers before and after on the same scenario, d2bot CPU per slot reported, no behaviour change in decisions (same seed gives same journal for a short scripted run).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pprof profile of an idle and a fighting slot with top 10 in docs/probes/d2bot-cpu-profile-2026-12-18.md
- [ ] #2 cheap hot spots fixed with before/after CPU per slot
- [x] #3 follow-up cards listed for larger fixes
<!-- AC:END -->
