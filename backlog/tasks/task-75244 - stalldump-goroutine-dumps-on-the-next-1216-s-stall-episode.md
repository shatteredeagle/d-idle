---
id: TASK-75244
title: 'stalldump: goroutine dumps on the next 1,216 s stall episode'
status: "Verify"
assignee:
  - credit-runner
created_date: '2026-12-21T01:37:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69135000
card: "stalldump"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: "agent/board-1223c"
lane: next
verify: "live"
partial: true
partial_reason: "box 1 is the live episode capture (next stall over 1,216 s); code and probe doc merged"
verified: U
controls: TODO
result: "docs/probes/stalldump-2026-12-20.md read from the files of arms SXQD6110, SXO6110, SXQN6110 (earlier arms A3009 and G3011: see the probe doc). Verified from files, not a merged-build claim: all three arms are Unverified lab arms. Hero alive in all three. Acting goroutine is the Runner in the refusal loop (handleRefused outcome.go:201 -> waitIn, a Step reply wait, and the re-pick target0 goal.go:1177 -> starveArea -> guardedAreas -> beyondClosedRoad/Route), reason: route guard, no town portal for the underground_passage road; the stallroot3 fix names this. Criterion 1 NOT met: the two dumps are 5 s apart (not 30), the status files are truncated at about 609 bytes, the d2dtrace counters are the periodic 30 s lines (no sidecar before/after pair), and the SXQN dumps precede the first mode-no-exit hit by about 3 min. Earlier arms A3009 and G3011: dumps read, second dump fell into shutdown or was never taken; root cause same refusal loop."
evidence: "zstd -dc of each arm out/*.bot.log.zst (mode-no-exit, d2dtrace, minute lines), pprof/stall-goroutine1-* and 2-*, pprof/stall-status-* under the night-2026-12-18-L arm dirs; tables in docs/probes/stalldump-2026-12-20.md"
owns:
  - "docs/probes/stalldump-2026-12-20.md"
exclusive: []
contracts: []
live_check: "next stall episode over 1,216 s: two goroutine dumps 30 s apart, one status read, d2dtrace counters before and after (box 1)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 2 (probe, no code; Haiku collects, the lab lead reads). Why: 2 of 4 killing arms went RED with 7,748 virtual seconds of silent stepping and the root cause is unknown. Depends on the merged pprof routes and on crowdtrip merging. Its result names the loop that card stallroot then fixes. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 On the next episode over 1,216 s: two goroutine dumps 30 wall seconds apart, one status read (is the hero dead), the d2dtrace step and dump counters before and after
- [x] #2 The acting goroutine's top 10 frames are pasted on the card; the dump files sit under <arm>/pprof/ (pprof routes are merged)
<!-- AC:END -->
