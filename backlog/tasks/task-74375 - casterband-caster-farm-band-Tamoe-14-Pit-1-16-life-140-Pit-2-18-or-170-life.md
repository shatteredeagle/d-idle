---
id: TASK-74375
title: >-
  casterband: caster farm band Tamoe 14, Pit 1 16 (life 140), Pit 2 18 or 170
  life
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T16:50:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 68739000
card: "casterband"
no_milestone: "0.1.9 cut owner decision 2026-12-13"
branch: agent/casterband
lane: next
ship: on
verified: live
live_check: "next earned night run: success = farm band pick log line with id caster_*_late (Tamoe 14-15, Pit 1 16-17, Pit 2 18-21) for a caster at those levels with Catacombs guard-closed; writes after start 0"
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/bot/plan_farmband_late_test.go"
exclusive: []
contracts: []
result: "Every class family now carries the SME late band as fallback rows (Catacombs guard-closed): Tamoe 14-15 (life 126), Tamoe hold 16-17, Pit 1 16-17 (life 140), Pit 2 early 16-17 (life 170), Pit 2 18-21 (life 140) for caster, martial, Sorceress and Paladin; the old tamoe_pit2_late row is retired. Barbarian keeps its gates (168/192/216) with non-overlapping windows (Tamoe 14-15, Pit 1 16-17, Pit 2 18-21) plus a Tamoe hold row 16-17 (168), fixing the overlap where Tamoe beat Pit 1 and Pit 2 never showed. Paladin has an active v3 level plan so ApplyFarmBand skips it: its rows are data only, pinned in plandata. effcfg config hash e695d04cfde3 -> 06c3ea44b075. Tested offline, mechanism verified live by the assert evaluator."
evidence: "tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 7 arms, none FAIL; e.g. arm SXNB26402 seed 6402 pin 72b6c347d5 (merge is an ancestor, Earned, writes after start 0), count 101, first at virtual minute 296"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-13 (SME note sme-caster-band-2026-12-12). No contract names the band. Done when tests and preflight are clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 caster and sorceress rows: Tamoe from clvl 14, Pit 1 from 16 with life 140, Pit 2 from 18 or from 16 with life 170
- [x] #2 Barbarian overlap fixed (Tamoe 14-15, Pit 1 16-17, Pit 2 18+); Paladin and martial get the caster band; tamoe_pit2_late retired
- [x] #3 tests on Sorceress and Necromancer; new effcfg config hash recorded
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
