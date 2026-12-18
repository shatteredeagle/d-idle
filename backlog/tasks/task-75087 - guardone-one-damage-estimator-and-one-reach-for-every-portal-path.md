---
id: TASK-75087
title: 'guardone: one damage estimator and one reach for every portal path'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T20:46:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69028000
card: "guardone"
branch: agent/guardone
lane: now
verified: U
partial: true
partial_reason: "ON needs knob combat.guardOne (internal/env, docs/knobs.md, data/darklaunch row) and updated legacy tests, outside owns; patch in the report. Seam is OFF."
owns:
  - "internal/combat/castguard.go"
  - "internal/combat/danger.go"
  - "internal/combat/crowd.go"
  - "internal/resource/castguard.go"
  - "internal/bot/earlyexit.go"
  - "internal/combat/guardone_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. One estimator (DangerScore/HitDamage over the measured 3.5 s exposure) and one reach (combat.dangerMeleeReach/dangerRangedReach) for the cast guard, the crowd abandon and the potion burst; crowd portal reachable with 8 in the crowd and 2 in reach (Sorceress, Paladin tests). ONE waiver: a softcore hero at or below its chicken line casts anyway. Seam default off (zero diff); curse retreat path left to a patch."
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/resource ./internal/bot on the worker host; TestGuardOne*"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review C (docs/probes/fable-review-fbsafety-2026-12-18.md) finding 2 and card guardone: the cast guard means 'nobody within 8 subtiles'; it is strict at high life and waived at the chicken line, four portal paths skip it, and the correct estimator (danger score, HitDamage) is dark; the live GS/GQ logs show 'combat early portal skipped gate=cast-blocked' as the dominant gate (GQ 30-57 per run) and every dmgfix death still follows a cast-blocked skip (docs/probes/dmgunits-paladin-2026-12-18.md). Acceptance (from the review): the guard reads HitDamage; the chicken-line, burst, abandon and curse portals ask the same test with ONE stated waiver; a test shows the crowd portal reachable with 8 in the crowd and 2 in reach, for two builds; zero diff with the knob off (default off or on per the review: new work ships on only if the offline replay (safereplay, TASK-75056) shows the guard is never the reason to die; otherwise ship behind a dark knob with a data/darklaunch row and enable criteria = paired earned arms, dmgunits style). Build-specific damage and reach in profile/table data, not literals. guardone and leavetime both touch safety.go: one after the other. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one estimator and one reach for all portal paths, two-build tests, knob off = zero diff
<!-- AC:END -->
