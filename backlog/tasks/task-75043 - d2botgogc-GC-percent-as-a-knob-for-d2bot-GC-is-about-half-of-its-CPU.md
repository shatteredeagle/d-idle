---
id: TASK-75043
title: 'd2botgogc: GC percent as a knob for d2bot (GC is about half of its CPU)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T14:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69011000
card: "d2botgogc"
branch: agent/d2botgogc
lane: now
verified: U
owns:
  - "cmd/d2bot/main.go"
  - "cmd/d2bot/heapguard.go"
  - "cmd/d2bot/heapguard_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-18: d2bot performance is priority 1 (more CPU headroom opens more test lanes). Live profile (docs/probes/d2bot-cpu-live-profile-2026-12-18.md): GC mark workers are 39-46% of d2bot samples at 107-165% of a core, RSS 176-185 MB. The cheapest lever is the GC percent: add a knob (bot.gcPercent, int, default today's 100 = no change; shipped value chosen by measurement) applied at start with debug.SetGCPercent, keeping heapguard's SetMemoryLimit as the ceiling (cmd/d2bot/heapguard.go:54) so a higher percent cannot run away. Measure offline first (GOGC=100/200/400 on a replayed dump loop or the existing benchmarks: CPU seconds per 1000 snapshots, peak RSS), then propose the value; the live read comes from lab (card d2botreprof). Decisions unchanged. Done when: the knob exists with a test, the offline table shows CPU and RSS per setting, and a recommended default with the RSS cost is in the result (merged, not verified live unless a lab run says otherwise).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 knob bot.gcPercent applied at start, heapguard limit kept, test
- [ ] #2 offline table CPU and RSS for GOGC 100/200/400
<!-- AC:END -->
