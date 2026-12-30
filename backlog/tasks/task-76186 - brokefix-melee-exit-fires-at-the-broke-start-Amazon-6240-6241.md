---
id: TASK-76186
title: 'brokefix: melee exit fires at the broke start (Amazon 6240/6241)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T11:39:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69530000
card: "brokefix"
serves: "bot-pilot"
no_milestone: "bug fix in a dark knob path, lab runs the row later"
branch: agent/brokefix
lane: next
verified: U
result: "Cause V: the start Javelin in the pack (log: pack isc x1, jav x1, tsc x1) made meleeExitDue return false; guard removed (bow path only). Play-behaviour change when knob on; merged, not verified live."
evidence: "go test -p 1 ./internal/town (TestAmmoMeleeExitStartJavelinInPack failed before, passes after); logs 6240 and 6241 brk-out"
owns:
  - "internal/town/ammo.go"
  - "internal/town/brokefix_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-30 11:51'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the forced-broke Amazon runs 6240/6241 never fired the melee exit. Done when a test with the run's pack fails before and passes after.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cause traced in the 6240/6241 logs
- [x] #2 fix with a test reproducing the start (pack holds the start javelin), Amazon and Paladin
<!-- AC:END -->
