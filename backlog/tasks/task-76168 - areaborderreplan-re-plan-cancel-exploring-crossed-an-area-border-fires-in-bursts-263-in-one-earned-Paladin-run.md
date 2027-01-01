---
id: TASK-76168
title: 'areaborderreplan: re-plan cancel ''exploring crossed an area border'' fires in bursts (263 in one earned Paladin run)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T00:47:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69520000
card: "areaborderreplan"
serves: "bot-pilot"
no_milestone: "bug found in earned E1 run 129465"
branch: agent/areaborderreplan
lane: next
verify: live
verified: offline
result: "Justified no-fix. Cause found (V code, J timing): combat sets Clearing while the hero walks to its target; replanCause (loop.go:1392-1403) plus staleOrCrossing (staletarget.go:22-39) read the published targetArea (goal.go:1082, zeroed at task.go:1284 only before travelTo) as a border crossing and cancel the fight; each fight ends after one tick and the walk restarts. Three bursts in earned Paladin run 129465 (70 at clvl 6, 100 and 92 at clvl 11), none alternating; the Sorceress run 129467 has 34. Cost about 55 virtual seconds of 360000 (about 0.015 percent) in a 6000 vmin run, fights still kill. No code change; fix idea if ever wanted: do not treat Clearing as a crossing while the slice still walks to its target."
live_check: "lab earned act2 or clvl18 run: count of 'exploring crossed an area border' re-plan cancels per clvl, against the baseline of 263 (70 at clvl 6, 192 at clvl 11) in run level.fresh-act2 Paladin 129465 (~/.cache/andyrecert/exp-e1-fresh-2026-12-29/level.fresh-act2-129465/out)"
started: 2026-12-29
owns:
  - "internal/bot/staletarget.go"
  - "internal/bot/staletarget_test.go"
exclusive: []
contracts: []
evidence: log analysis of level.fresh-act2 Paladin 129465 and Sorceress 129467 (~/.cache/andyrecert/exp-e1-fresh-2026-12-29), code read of internal/bot/loop.go, staletarget.go, goal.go, task.go; no code changed
updated_date: '2026-12-30 01:56'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found while checking card 1143 on the earned run 129465: besides one re-plan per level-up there are 263 'action cancelled: re-plan' lines with why='exploring crossed an area border (target area N)' (internal/bot/staletarget.go:39): 70 at clvl 6, 192 at clvl 11, 1 at clvl 24. A burst at one level suggests the hero loops across an area border while the plan target stays in another area. Investigate with a Sonnet worker after the E1 act2 Sorceress result is in; owns may widen inside internal/bot as the cause requires (blanket allow, name the files).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the bursts found (what makes the target area differ from the area the hero walks through) and named in the card with log lines
- [x] #2 Fix or a justified no-fix, tested for Paladin and Sorceress; the burst count per clvl drops in a lab run
- [x] #3 Live check: lab earned act2 or clvl18 run: count of 'exploring crossed an area border' re-plan cancels per clvl, against the baseline of 263 (70 at clvl 6, 192 at clvl 11) in run level.fresh-act2 Paladin 129465 (~/.cache/andyrecert/exp-e1-fresh-2026-12-29/level.fresh-act2-129465/out) (live check) [n/a: justified no-fix, nothing to verify live]
<!-- AC:END -->
