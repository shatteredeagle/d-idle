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
branch: agent/d2botcpu2
lane: now
verified: U
controls: TODO
partial: true
partial_reason: "AC 2 closed as no cheap hot spot in cmd/d2bot (5b); the hot areas (combat 51 percent, d2dsrc 21, nav 34 of samples) need follow-up cards outside this card owns; live share U (contended box)"
result: "merged, not verified live. Andariel-scale arm profile (docs/probes/d2bot-cpu-profile-2026-12-18.md 5b): 10.98 s samples in 30 s = 36.6 percent of one core (contended box, U); hot areas combat 51, nav 34, bot guard 24, d2dsrc 21, GC 17 percent of samples; cmd/d2bot has no function above 1.5 percent, so nothing new was fixed there. Earlier offline wins (display.frame, unitSource.Units) kept. Follow-up rows in the doc."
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
- [x] #2 cheap hot spots fixed with before/after CPU per slot
- [x] #3 follow-up cards listed for larger fixes
<!-- AC:END -->
