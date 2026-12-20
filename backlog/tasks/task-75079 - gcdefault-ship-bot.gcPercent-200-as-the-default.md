---
id: TASK-75079
title: 'gcdefault: ship bot.gcPercent 200 as the default'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T18:21:00Z'
updated_date: '2026-12-18T19:27:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69027000
card: "gcdefault"
result: "Closed 2026-12-20 (cleanup TASK-75229): default gcPercent 200 ships ON: arms that set no gc knob (e.g. GA6186, knobs only castGuardMode) log gcPercent 200 in gcfacts; the motivating perf pair MC (100) vs MD (200) is in the cache (card cites 69.1 vs 86.4 cpu_s per game hour, S: read from the card). Original result: Merged, not verified live beyond the lane-lab pair that motivated it (MC/MD, tree 3fa190797: 69.1 vs 86.4 cpu_s_per_game_hour, GC cycles per minute 257 vs 546). bot.gcPercent default 100 -> 200 in internal/env/tuning_bot.go, ships ON, the heap guard limit stays the ceiling; docs/knobs.md row regenerated; TestGCPercentDefaultIs200 plus the existing row-override test TestStartGCPercentRowKnob (cmd/d2bot/gcfacts_test.go). effcfg --app --check holds (config d1d0053a483a). Also the cmd/d2bot tests (heapguard_test.go, gcfacts_test.go) now expect 200; owns widened on the coordinator's word (2026-12-18)."
evidence: "go vet ./internal/env; go test -p 1 -count=1 ./internal/env ./tools/knobdump; go test -p 1 -count=1 -run GCPercent ./cmd/d2bot; go run ./cmd/effcfg --app --check exit 0; tools/preflight-local.sh.; cleanup 2026-12-20: gcfacts gcPercent 200 in GA6186 bot log; arms MC and MD ARM.txt; merge 5f03e2b3f3 (agent/gcdefault)"
branch: agent/gcdefault
lane: now
verified: live
owns:
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "internal/env/gcdefault_test.go"
  - "cmd/d2bot/heapguard_test.go"
  - "cmd/d2bot/gcfacts_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Live result (lane-lab, 2026-12-18, tree 3fa190797, 26 min each, same time, profiler on; files in the lab run dir MC/ and MD/ under night-2026-12-18-L): bot.gcPercent 100 (MC) vs 200 (MD, log line percent=200 source=dashboard verified): cpu_s_per_game_hour 86.4 vs 69.1 (-20%), gcfacts gcCycles per minute 546 vs 257 (-53%), gcPauseMs per minute 38 vs 18, gcBgMarkWorker share at minute 25 32.7% vs 21.3%, pace ratio 17.4 vs 18.7, allocation rate the same (about 14k MB per minute); cost: heapAllocMB 39 vs 58, d2bot RSS at end 159 vs 193 MB. Caveats: different seeds (6178 vs 6179), min-4 window really minute 3.5. Change: the default of bot.gcPercent in internal/env/tuning_bot.go from 100 to 200 (range 50..800 unchanged), docs/knobs.md regenerated, a test that the default is 200 and a row knob still overrides it; the heap guard memory limit stays the ceiling. Ships ON (not dark: no play decision changes). Owner priority 1 (performance). Result: merged, verified live by the MC/MD pair (one pair); NIGHT_CFG hash will change: say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default 200, knobs.md regenerated, test default and row override
<!-- AC:END -->
