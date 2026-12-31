---
id: TASK-75460
title: 'obsdps: log the observed damage rate of the portal guard once per boss fight'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:47:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69248000
card: "obsdps"
no_milestone: "instrumentation of merged card threatobs 75267"
branch: "agent/board-1223c"
lane: next
verify: live
verified: live
result: "verified in a stored Earned arm (owner decision 2026-12-25, mechanism assert): mechanism line fires in Earned arms: 'combat obs dps' 6845 lines in SXN26709 (night-2026-12-24-AF, Necromancer, pin cae250f5c8, ledger run_label Earned, writes_after_start 0) of which 32 boss:true known:true; 2880 lines (71 boss:true) in SXA26717; fields observed, static, known, boss, life present. 24 boss run lines in SXN26709. Earlier result: merged, not verified live: noteObsDps in internal/combat/obslog.go writes one 'combat obs dps' line per fight (observed, static, known, boss, life) the first time the portal cast guard tests the damage rate; call added in fighter.go; test obslog_test.go; no behaviour change"
live_check: "an earned run logs 'combat obs dps' lines, one per boss fight with observed, static and known fields"
started: 2026-12-22
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/obslog.go"
  - "internal/combat/obslog_test.go"
exclusive: []
contracts: []
evidence: "stored log read 2026-12-25: grep -c 'combat obs dps' = 6845/2880, grep boss:true = 32/71; git merge-base --is-ancestor 03c94dc4fc cae250f5c8 yes"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable tracker 75267 has no observable proof in arm logs (lane-lab lightning group read). Grep internal/ found no existing line. Log only, not CFG. Hero lane card run on coordinator authority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One slog line 'obs dps' (observed dps, static estimate, known, boss) logged once per fight when the cast guard consults ObsDps; no behaviour change
- [x] #2 Live check: an arm log shows one 'obs dps:' line per boss fight with observed, static and known fields (live check)
<!-- AC:END -->
