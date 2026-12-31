---
id: TASK-1597
title: 'adaptsave: save point in place, corpse guard, adaptive spacing (dark)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T02:33:00Z'
labels:
  - bot
  - feature
  - dark
  - merged-not-verified
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 730000
card: "adaptsave"
branch: agent/adaptsave
ship: dark
owns:
  - "internal/bot/savepoint.go"
  - "internal/bot/savepoint_test.go"
  - "internal/bot/splitlog.go"
  - "internal/bot/observe.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "docs/adaptive-save.md"
  - "data/darklaunch/bot.savePointInPlace.json"
  - "data/darklaunch/bot.savePointCapMin.json"
  - "data/darklaunch/bot.savePointRiskPct.json"
  - "backlog/tasks/task-1598 - dark-bot.savePointCapMin-ledger-mirror.md"
  - "backlog/tasks/task-1599 - dark-bot.savePointInPlace-ledger-mirror.md"
  - "backlog/tasks/task-1600 - dark-bot.savePointRiskPct-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "bot.savePointInPlace"
result: "Corpse guard ON (no relaunch save point while a worthwhile corpse is unretrieved). Dark knobs bot.savePointInPlace (d2d save verb instead of Save and Exit; relaunch kept for game.exe, --no-save, knob 0), bot.savePointCapMin and bot.savePointRiskPct (adaptive spacing, both 0). Minute line gains age, riskXP, savesInPlace. Offline tests only, not verified live (U). Graduation: docs/adaptive-save.md enable plan, flip_plan questy 2h."
evidence: "internal/bot TestSavePointCorpseGuard, TestSavePointInPlaceSavesWithoutRelaunch, TestSavePointInPlaceFailureAndFallback, TestSavePointAdaptiveSpacing (two classes or levels, fake clock, fake saver); log line 'save point: saved in place'. verified: offline | 2026-12-24 verifybatch1, tip 8c98abb7e5: 0 'save point.*deferred' or 'corpse guard' lines in P1, P2 and S2: no unretrieved worthwhile corpse at a save point in these runs; not exercised, stays Verify"
lane: "later"
live_check: "earned Paladin run with a worthwhile unretrieved corpse at a save point: success: log shows the relaunch save point deferred (corpse guard). Dark knobs: see data/darklaunch/bot.savePointInPlace.json (the save-point 'save and re-entering' relaunch is seen 2494 times in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 class runs, in-place verb unrun)."
lane_note: "kept in Verify: live check still wanted: the corpse guard ON half has no log line in the earned run; the dark knobs bot.savePointInPlace and bot.savePointCapMin are tracked by their ledger rows (enable criteria: lab soak)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: save points cost a restart and a cut video feed; d2d can save in place (docs/research/adaptive-restart-design-2026-12-03.md). Done when: the guard, the dark knobs, tests and the enable plan exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Corpse guard on by default with a test
- [x] #2 bot.savePointInPlace dark knob uses the d2d save verb, relaunch kept otherwise
- [x] #3 Adaptive spacing knobs and age/riskXP log fields
- [x] #4 Tests for two classes with fake clock and saver; enable plan documented
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: not verified live (offline tests only); live checklist in docs/adaptive-save.md
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): 0 'save point.*deferred' or 'corpse guard' lines in P1, P2 and S2: no unretrieved worthwhile corpse at a save point in these runs; not exercised, stays Verify
