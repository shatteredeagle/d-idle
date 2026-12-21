---
id: TASK-1574
title: 'splitsave: save through d2d at each quest split, exact snapshots'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T19:53:00Z'
updated_date: '2026-12-03T20:54:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 720000
card: "splitsave"
branch: agent/splitsave
owns:
  - "internal/bot/splitlog.go"
  - "internal/bot/splitlog_test.go"
  - "internal/bot/runner.go"
  - "internal/splits/splits.go"
  - "internal/env/tuning_bot.go"
  - "cmd/d2splits/main.go"
  - "cmd/d2splits/main_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "docs/splits.md"
  - "docs/research/fork-save-verb-2026-12-03.md"
exclusive: []
contracts: []
result: "bot.saveAtSplit (default 1) calls d2d save at a non-pre split; split line saved=; d2splits snapshot -log lag 0. Offline tests only, not verified live (U). Ships ON: the verb writes the file Save and Exit would write, no state change, only with a d2d control channel and without --no-save; no dark launch needed. [bclean-verify2 2026-12-20] Verified live: save at each quest split: the split lines carry saved=true (5 of 5) in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)."
evidence: "andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): 5 split lines with \"saved\":true, 'split save ok'"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: a split snapshot lagged up to one save interval behind the split (the .d2s is written only on Save and Exit). d2d has a save control verb, so at a split the bot saves through it and the snapshot is exact. Done when: split line has saved=true and d2splits snapshot -log gives lag 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Split line carries saved after the d2d save verb (knob bot.saveAtSplit); d2splits snapshot -log uses lag 0 when saved; offline tests with a fake saver, two classes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
