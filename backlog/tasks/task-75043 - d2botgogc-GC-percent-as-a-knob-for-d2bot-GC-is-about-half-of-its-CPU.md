---
id: TASK-75043
title: 'd2botgogc: GC percent as a knob for d2bot (GC is about half of its CPU)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:17:00Z'
updated_date: '2026-12-18T16:17:00Z'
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
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): knob bot.gcPercent applied before the heap guard; confirmed in earned runs: gcfacts lines in the night-2026-12-18-L bot logs show the applied gcPercent (card gcfacts 75058, default 200 by gcdefault 75079). Original result: merged, not verified live. Knob bot.gcPercent (default 100 = no change) and applyGCPercent exist with tests; the call is wired in cmd/d2bot/live.go before the heapguard goroutine (owns widened by the coordinator 12-18; the call line itself has no test). Offline table below; recommended 200."
evidence: "go test -p 1 ./cmd/d2bot ./internal/env; offline loop table in this card; cleanup 2026-12-20: gcfacts log lines, e.g. GA6186 and GQG arms (bot.gcPercent=200); merge 10f48cf69d (agent/d2botgogc)"
owns:
  - "cmd/d2bot/main.go"
  - "cmd/d2bot/heapguard.go"
  - "cmd/d2bot/heapguard_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "cmd/d2bot/live.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner order 2026-12-18: d2bot performance is priority 1 (more CPU headroom opens more test lanes). Live profile (docs/probes/d2bot-cpu-live-profile-2026-12-18.md): GC mark workers are 39-46% of d2bot samples at 107-165% of a core, RSS 176-185 MB. The cheapest lever is the GC percent: add a knob (bot.gcPercent, int, default today's 100 = no change; shipped value chosen by measurement) applied at start with debug.SetGCPercent, keeping heapguard's SetMemoryLimit as the ceiling (cmd/d2bot/heapguard.go:54) so a higher percent cannot run away. Measure offline first (GOGC=100/200/400 on a replayed dump loop or the existing benchmarks: CPU seconds per 1000 snapshots, peak RSS), then propose the value; the live read comes from lab (card d2botreprof). Decisions unchanged. Done when: the knob exists with a test, the offline table shows CPU and RSS per setting, and a recommended default with the RSS cost is in the result (merged, not verified live unless a lab run says otherwise).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob bot.gcPercent applied at start, heapguard limit kept, test
- [x] #2 offline table CPU and RSS for GOGC 100/200/400
<!-- AC:END -->

## Offline measurement (2026-12-18) and recommendation
Method (V, run locally at nice 19, temporary test file not committed): a test binary of cmd/d2bot holds a 1.3 M object pointer-bearing ballast (about 115 MB live heap, to resemble the 176 to 185 MB RSS of the live profile), then runs 20000 loops of `display.OnSnapshot` + `unitSource.Units` + `display.frame` over the 60-monster fight snapshot (`busySnap`), GOGC set by environment, 3 runs each. CPU = rusage user+sys of the loop, per 1000 snapshots. Peak RSS is `Maxrss` of the whole process and includes the ballast build phase (which itself grows with GOGC), so it overstates steady state a little. A synthetic loop, not live play.

| GOGC | CPU s per 1000 snapshots (3 runs) | GCs per 1000 | peak RSS MB (3 runs) |
|---|---|---|---|
| 100 | 0.116 / 0.119 / 0.123 | about 30 | 209 / 248 / 224 |
| 200 | 0.078 / 0.087 / 0.083 | about 13 | 268 / 244 / 254 |
| 400 | 0.072 / 0.066 / 0.063 | about 5 | 262 / 272 / 272 |

Reading: 200 cuts the loop CPU by about 30 percent, 400 by about 45 percent, with 400 giving little over 200. A higher percent lets the heap grow to live*(1+pct/100) before a collection, so the worst case RSS at live heap L is L*2 (100), L*3 (200), L*5 (400); measured peak rose about 20 to 40 MB at 200 and 40 to 50 MB at 400 on this loop. These are U for live: the real saving is the share of the 39 to 46 percent GC mark samples, to be read by card d2botreprof.

Recommendation (J, not changed here): ship bot.gcPercent 200 as the canary value after d2botreprof reads it live, expecting roughly +30 to +90 MB RSS (live heap about 90 MB, so up to ~270 MB at the worst point) and about 30 percent less GC CPU; the heap guard's soft limit (bot.heapLimitMB 4096 x 125 percent) is far above that and stays the ceiling. 400 is not worth the extra memory.

## Wiring
`applyGCPercent(pct)` (cmd/d2bot/heapguard.go) is not called yet: the tuning is only in scope in `cmd/d2bot/live.go`, which is not in `owns:`. Patch for the card that owns it, in live.go right before the `heapguard` goroutine (about line 275):
```go
applyGCPercent(tune.Bot.GCPercent)
```
