---
id: TASK-368
title: >-
  hourfix: first-hour time sinks (bounce ban, idle clear, Den claim, Cold Plains
  order, junk pickup)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-12T16:33:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 237000
card: "hourfix"
result: "Five first-hour fixes (cave-side bounce skip, bot.clearIdleMin 3, claimed Den not re-run, melee Cold Plains at clvl 4 with Den first, loot.poorMinSell 20) with tests; estimated 15+ min of the hour; NOT verified live. closecards3: ticked #6 (merged through the merge gate (merge commit on main))."
owns:
  - "docs/hourfix.md"
  - "internal/bot/loop.go"
  - "internal/bot/goal.go"
  - "internal/bot/leveling.go"
  - "internal/bot/task.go"
  - "internal/bot/lifelog.go"
  - "internal/bot/runner.go"
  - "internal/plandata/progression-normal.json"
  - "docs/plan/data/progression-normal.json"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_loot.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
lane: next
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fixes from docs/probes/hour1-analysis-2026-11-12.md. Done when each fix has a test and docs/hourfix.md tags it V/U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bounce skip takes the cave, not the transit area
- [x] #2 bot.clearIdleMin ends an idle leveling field
- [x] #3 a claimed Den is no quest run again
- [x] #4 melee Cold Plains at clvl 4, Den first
- [x] #5 poorMinSell 20
- [x] #6 whole-repo gate, race, checks green
<!-- AC:END -->
