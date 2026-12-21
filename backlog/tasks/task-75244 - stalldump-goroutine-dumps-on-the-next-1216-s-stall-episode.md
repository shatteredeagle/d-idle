---
id: TASK-75244
title: 'stalldump: goroutine dumps on the next 1,216 s stall episode'
status: Proposed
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
branch: agent/lab-cards-2026-12-21b
lane: next
verify: live
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
controls: TODO
result: "dumps read for A3009 and G3011, root cause = broke town refusal loop (see report ~/.cache/tick/stalldump-report-2026-12-21.md; dumps under <arm>/pprof/stall-*). Acting goroutine top frames: net.Conn.Read, bufio.ReadSlice, d2dctl.readRaw client.go:392, readReply client.go:360, exchange1 client.go:334, exchange client.go:317, Do client.go:220, Step verbs.go:523, d2dinput.Pacer.Sleep pacer.go:124, then bot waitIn fieldpause.go:29 <- handleRefused outcome.go:200 <- do loop.go:502 <- travel goal.go:1404; refusal: no town portal for the underground_passage road. Criterion 1 NOT fully met: the second dump 30 s later fell into shutdown (A3009) or was never taken (G3011, empty status reads), B3011 had no dump (no mode-no-exit hit), d2dtrace counters not read; sidecar v2b (dump on campaign-stall and on 30 virtual min with no kill or xp change, dump 2 at +5 s, status never empty) is live for the J arms and new arms, not yet proven by an episode. Verified live: dumps are from real Earned-label arms; not a merged-build claim."
owns:
  - "docs/probes/stalldump-2026-12-20.md"
exclusive: []
contracts: []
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
